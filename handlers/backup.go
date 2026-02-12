package handlers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"hair/database"
	"hair/models"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
	"github.com/xuri/excelize/v2"
	"gopkg.in/gomail.v2"
)

// InitCronJobs 初始化定时任务
func InitCronJobs() {
	c := cron.New()
	// 每天 23:00 自动备份并发送邮件
	_, err := c.AddFunc("0 23 * * *", func() {
		log.Println("开始执行每日自动备份...")
		if err := BackupAndSendEmail(); err != nil {
			log.Println("自动备份失败:", err)
		} else {
			log.Println("自动备份完成")
		}
	})
	if err != nil {
		log.Println("创建定时任务失败:", err)
		return
	}
	c.Start()
	log.Println("定时备份任务已启动（每天23:00执行）")
}

// BackupAndSendEmail 备份数据并发送邮件
func BackupAndSendEmail() error {
	// 生成 Excel 文件
	filePath, err := generateExcel()
	if err != nil {
		return fmt.Errorf("生成Excel失败: %v", err)
	}

	// 获取系统设置
	var settings models.SystemSetting
	database.DB.First(&settings)

	if settings.Email == "" {
		return fmt.Errorf("店长邮箱未设置，请先在系统设置中配置邮箱")
	}

	// 发送邮件
	err = sendEmail(settings.Email, filePath)
	if err != nil {
		return fmt.Errorf("发送邮件失败: %v", err)
	}

	AddLog("数据备份", "自动备份并发送邮件至: "+settings.Email)
	return nil
}

// generateExcel 生成会员数据 Excel 文件
func generateExcel() (string, error) {
	f := excelize.NewFile()
	sheet := "会员信息"
	index, _ := f.NewSheet(sheet)
	f.DeleteSheet("Sheet1")
	f.SetActiveSheet(index)

	// 设置表头
	headers := []string{"ID", "姓名", "性别", "年龄", "联系方式", "余额(元)", "注册时间", "更新时间"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	// 表头样式
	style, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 12, Color: "#FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#409EFF"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "#D4D4D4", Style: 1},
			{Type: "top", Color: "#D4D4D4", Style: 1},
			{Type: "bottom", Color: "#D4D4D4", Style: 1},
			{Type: "right", Color: "#D4D4D4", Style: 1},
		},
	})
	endCol, _ := excelize.CoordinatesToCellName(len(headers), 1)
	f.SetCellStyle(sheet, "A1", endCol, style)

	// 获取所有会员
	var members []models.Member
	database.DB.Order("id asc").Find(&members)

	for i, m := range members {
		row := i + 2
		f.SetCellValue(sheet, fmt.Sprintf("A%d", row), m.ID)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), m.Name)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", row), m.Gender)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", row), m.Age)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", row), m.Phone)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", row), m.Balance)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), m.CreatedAt.Format("2006-01-02 15:04:05"))
		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), m.UpdatedAt.Format("2006-01-02 15:04:05"))
	}

	// 设置列宽
	f.SetColWidth(sheet, "A", "A", 8)
	f.SetColWidth(sheet, "B", "B", 15)
	f.SetColWidth(sheet, "C", "C", 8)
	f.SetColWidth(sheet, "D", "D", 8)
	f.SetColWidth(sheet, "E", "E", 15)
	f.SetColWidth(sheet, "F", "F", 12)
	f.SetColWidth(sheet, "G", "G", 22)
	f.SetColWidth(sheet, "H", "H", 22)

	// 添加交易汇总sheet
	txSheet := "交易汇总"
	f.NewSheet(txSheet)
	txHeaders := []string{"ID", "会员ID", "金额(元)", "类型", "备注", "交易时间"}
	for i, h := range txHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(txSheet, cell, h)
	}

	var transactions []models.Transaction
	database.DB.Order("created_at desc").Find(&transactions)

	for i, t := range transactions {
		row := i + 2
		f.SetCellValue(txSheet, fmt.Sprintf("A%d", row), t.ID)
		f.SetCellValue(txSheet, fmt.Sprintf("B%d", row), t.MemberID)
		f.SetCellValue(txSheet, fmt.Sprintf("C%d", row), t.Amount)
		typeStr := "充值"
		if t.Type == "deduction" {
			typeStr = "扣费"
		}
		f.SetCellValue(txSheet, fmt.Sprintf("D%d", row), typeStr)
		f.SetCellValue(txSheet, fmt.Sprintf("E%d", row), t.Remark)
		f.SetCellValue(txSheet, fmt.Sprintf("F%d", row), t.CreatedAt.Format("2006-01-02 15:04:05"))
	}

	f.SetColWidth(txSheet, "A", "A", 8)
	f.SetColWidth(txSheet, "B", "B", 10)
	f.SetColWidth(txSheet, "C", "C", 12)
	f.SetColWidth(txSheet, "D", "D", 8)
	f.SetColWidth(txSheet, "E", "E", 20)
	f.SetColWidth(txSheet, "F", "F", 22)

	// 确保备份目录存在
	os.MkdirAll("backups", os.ModePerm)

	fileName := fmt.Sprintf("backups/会员数据_%s.xlsx", time.Now().Format("2006-01-02"))
	if err := f.SaveAs(fileName); err != nil {
		return "", err
	}

	return fileName, nil
}

// SMTP 邮件配置（QQ邮箱）
const (
	smtpHost = "smtp.qq.com"
	smtpPort = 587
	smtpUser = "862422385@qq.com"
	smtpPass = "juvoolldtumvbdaj"
)

// sendEmail 发送邮件（附带 Excel + 数据库文件）
func sendEmail(to string, filePath string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", smtpUser)
	m.SetHeader("To", to)
	m.SetHeader("Subject", fmt.Sprintf("发型会员管理系统 - 数据备份 (%s)", time.Now().Format("2006-01-02")))
	m.SetBody("text/html", fmt.Sprintf(`
		<h3>发型会员管理系统 - 每日数据备份</h3>
		<p>备份时间: %s</p>
		<p>附件包含：</p>
		<ul>
			<li><b>会员数据 Excel</b> - 可用于在系统中通过「数据恢复」功能导入恢复</li>
			<li><b>hair.db 数据库文件</b> - 包含所有完整数据，换电脑时直接放到程序同目录下即可</li>
		</ul>
		<hr>
		<h4>🔧 数据恢复指南：</h4>
		<p><b>方式一（推荐）：</b>将附件中的 <code>hair.db</code> 文件放到程序所在的同一个文件夹中，启动程序即可恢复全部数据。</p>
		<p><b>方式二：</b>打开系统 → 数据恢复 → 上传附件中的 Excel 文件，即可恢复会员信息和交易记录。</p>
		<br>
		<p style="color:#999;">此邮件由系统自动发送，请勿回复。</p>
	`, time.Now().Format("2006-01-02 15:04:05")))

	// 附加 Excel 文件
	m.Attach(filePath)

	// 附加数据库文件（完整备份）
	dbPath := "hair.db"
	if _, err := os.Stat(dbPath); err == nil {
		dbBackupName := fmt.Sprintf("hair_backup_%s.db", time.Now().Format("2006-01-02"))
		m.Attach(dbPath, gomail.Rename(dbBackupName))
	}

	d := gomail.NewDialer(smtpHost, smtpPort, smtpUser, smtpPass)
	return d.DialAndSend(m)
}

// ManualBackup 手动备份（仅生成文件）
func ManualBackup(c *gin.Context) {
	filePath, err := generateExcel()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成备份文件失败: " + err.Error()})
		return
	}

	AddLog("手动备份", "手动生成备份文件: "+filePath)
	c.JSON(http.StatusOK, gin.H{"message": "备份成功", "file": filePath})
}

// ManualSendEmail 手动备份并发送邮件
func ManualSendEmail(c *gin.Context) {
	err := BackupAndSendEmail()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "备份并发送邮件成功"})
}

// DownloadBackup 下载备份文件
func DownloadBackup(c *gin.Context) {
	filePath, err := generateExcel()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成备份文件失败: " + err.Error()})
		return
	}

	fileName := fmt.Sprintf("会员数据_%s.xlsx", time.Now().Format("2006-01-02"))
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fileName))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.File(filePath)
}

