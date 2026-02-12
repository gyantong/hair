package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"hair/database"
	"hair/models"

	"github.com/gin-gonic/gin"
)

// GetMembers 获取会员列表（分页、搜索、排序）
func GetMembers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	search := c.Query("search")
	sortField := c.DefaultQuery("sort_field", "created_at")
	sortOrder := c.DefaultQuery("sort_order", "desc")

	var members []models.Member
	var total int64

	db := database.DB.Model(&models.Member{})

	// 搜索：支持姓名和手机号
	if search != "" {
		db = db.Where("name LIKE ? OR phone LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	db.Count(&total)

	// 校验排序字段
	allowedSortFields := map[string]bool{
		"id": true, "name": true, "balance": true, "created_at": true, "age": true,
	}
	if !allowedSortFields[sortField] {
		sortField = "created_at"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	offset := (page - 1) * pageSize
	db.Order(sortField + " " + sortOrder).Offset(offset).Limit(pageSize).Find(&members)

	c.JSON(http.StatusOK, gin.H{
		"data":      members,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetMember 获取单个会员详情
func GetMember(c *gin.Context) {
	id := c.Param("id")
	var member models.Member
	if err := database.DB.First(&member, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会员不存在"})
		return
	}
	c.JSON(http.StatusOK, member)
}

// CreateMember 添加会员（需要充值密码验证）
func CreateMember(c *gin.Context) {
	var input struct {
		Name     string  `json:"name"`
		Gender   string  `json:"gender"`
		Age      int     `json:"age"`
		Phone    string  `json:"phone"`
		Balance  float64 `json:"balance"`
		Password string  `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证充值密码
	if input.Password != rechargePassword {
		c.JSON(http.StatusForbidden, gin.H{"error": "操作密码错误"})
		return
	}

	member := models.Member{
		Name:    input.Name,
		Gender:  input.Gender,
		Age:     input.Age,
		Phone:   input.Phone,
		Balance: input.Balance,
	}
	initialBalance := member.Balance

	if err := database.DB.Create(&member).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建会员失败"})
		return
	}

	// 如果有初始充值金额，记录交易流水
	if initialBalance > 0 {
		tx := models.Transaction{
			MemberID: member.ID,
			Amount:   initialBalance,
			Type:     "recharge",
			Remark:   "新会员开卡充值",
		}
		database.DB.Create(&tx)
	}

	AddLog("添加会员", fmt.Sprintf("添加会员: %s, 手机: %s", member.Name, member.Phone))

	c.JSON(http.StatusCreated, member)
}

// UpdateMember 修改会员信息
func UpdateMember(c *gin.Context) {
	id := c.Param("id")
	var member models.Member
	if err := database.DB.First(&member, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会员不存在"})
		return
	}

	var input struct {
		Name   string `json:"name"`
		Gender string `json:"gender"`
		Age    int    `json:"age"`
		Phone  string `json:"phone"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Model(&member).Updates(map[string]interface{}{
		"name":   input.Name,
		"gender": input.Gender,
		"age":    input.Age,
		"phone":  input.Phone,
	})

	AddLog("修改会员", fmt.Sprintf("修改会员信息: %s (ID:%d)", member.Name, member.ID))

	// 重新查询返回最新数据
	database.DB.First(&member, id)
	c.JSON(http.StatusOK, member)
}

// 操作密码（固定，不可重置）
const (
	rechargePassword = "4321" // 充值密码（新增会员也用此密码）
	deductPassword   = "1234" // 扣费/删除密码
)

// DeleteMember 删除会员（需要密码验证）
func DeleteMember(c *gin.Context) {
	id := c.Param("id")

	var input struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证扣费/删除密码
	if input.Password != deductPassword {
		c.JSON(http.StatusForbidden, gin.H{"error": "操作密码错误"})
		return
	}

	var member models.Member
	if err := database.DB.First(&member, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会员不存在"})
		return
	}

	// 逻辑删除会员（设置 deleted_at，数据保留用于留痕）
	database.DB.Delete(&member)
	// 同时逻辑删除该会员的交易记录
	database.DB.Where("member_id = ?", id).Delete(&models.Transaction{})

	AddLog("删除会员", fmt.Sprintf("逻辑删除会员: %s (ID:%d)，数据已保留", member.Name, member.ID))

	c.JSON(http.StatusOK, gin.H{"message": "删除成功（数据已保留用于留痕）"})
}
