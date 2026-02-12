package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"hair/database"
	"hair/models"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// RestoreFromExcel 从 Excel 文件恢复数据
func RestoreFromExcel(c *gin.Context) {
	// 验证密码（使用充值密码，因为这是高危操作）
	password := c.PostForm("password")
	if password != rechargePassword {
		c.JSON(http.StatusForbidden, gin.H{"error": "操作密码错误"})
		return
	}

	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要上传的 Excel 文件"})
		return
	}

	// 打开上传的文件
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取文件失败"})
		return
	}
	defer src.Close()

	// 解析 Excel
	f, err := excelize.OpenReader(src)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析 Excel 文件失败，请确认文件格式正确"})
		return
	}
	defer f.Close()

	// ========== 恢复会员信息 ==========
	memberSheet := "会员信息"
	memberRows, err := f.GetRows(memberSheet)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未找到「会员信息」工作表"})
		return
	}

	memberCount := 0
	txCount := 0
	skipCount := 0

	for i, row := range memberRows {
		if i == 0 {
			continue // 跳过表头
		}
		if len(row) < 6 {
			continue // 数据不完整，跳过
		}

		name := row[1]
		gender := row[2]
		age, _ := strconv.Atoi(row[3])
		phone := row[4]
		balance, _ := strconv.ParseFloat(row[5], 64)

		// 解析注册时间
		var createdAt time.Time
		if len(row) >= 7 && row[6] != "" {
			createdAt, _ = time.ParseInLocation("2006-01-02 15:04:05", row[6], time.Local)
		}
		if createdAt.IsZero() {
			createdAt = time.Now()
		}

		// 检查是否已存在同名同手机号的会员（避免重复导入）
		var existing models.Member
		query := database.DB.Where("name = ?", name)
		if phone != "" {
			query = query.Where("phone = ?", phone)
		}
		if query.First(&existing).Error == nil {
			// 会员已存在，更新余额（取较大值，防止数据丢失）
			if balance > existing.Balance {
				database.DB.Model(&existing).Update("balance", balance)
			}
			skipCount++
			continue
		}

		// 创建新会员
		member := models.Member{
			Name:      name,
			Gender:    gender,
			Age:       age,
			Phone:     phone,
			Balance:   balance,
			CreatedAt: createdAt,
		}
		if err := database.DB.Create(&member).Error; err == nil {
			memberCount++
		}
	}

	// ========== 恢复交易记录 ==========
	txSheet := "交易汇总"
	txRows, err := f.GetRows(txSheet)
	if err == nil && len(txRows) > 1 {
		for i, row := range txRows {
			if i == 0 {
				continue // 跳过表头
			}
			if len(row) < 6 {
				continue
			}

			memberID, _ := strconv.ParseUint(row[1], 10, 64)
			amount, _ := strconv.ParseFloat(row[2], 64)

			// 解析交易类型
			txType := "recharge"
			if row[3] == "扣费" {
				txType = "deduction"
			}

			remark := row[4]

			// 解析交易时间
			var txTime time.Time
			if row[5] != "" {
				txTime, _ = time.ParseInLocation("2006-01-02 15:04:05", row[5], time.Local)
			}
			if txTime.IsZero() {
				txTime = time.Now()
			}

			// 检查该会员是否存在（包括刚导入的）
			var member models.Member
			if database.DB.First(&member, memberID).Error != nil {
				continue // 会员不存在则跳过该交易
			}

			// 检查是否已存在相同交易（避免重复导入：同会员、同金额、同时间）
			var existingTx models.Transaction
			if database.DB.Where("member_id = ? AND amount = ? AND created_at = ?",
				memberID, amount, txTime).First(&existingTx).Error == nil {
				continue // 交易已存在，跳过
			}

			tx := models.Transaction{
				MemberID:  uint(memberID),
				Amount:    amount,
				Type:      txType,
				Remark:    remark,
				CreatedAt: txTime,
			}
			if err := database.DB.Create(&tx).Error; err == nil {
				txCount++
			}
		}
	}

	AddLog("数据恢复", fmt.Sprintf("从Excel恢复数据：新增会员 %d 人，跳过已存在 %d 人，恢复交易记录 %d 条", memberCount, skipCount, txCount))

	c.JSON(http.StatusOK, gin.H{
		"message":      "数据恢复完成",
		"member_count": memberCount,
		"skip_count":   skipCount,
		"tx_count":     txCount,
	})
}
