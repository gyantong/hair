package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"hair/database"
	"hair/models"

	"github.com/gin-gonic/gin"
)

// TransactionInput 充值/扣费请求体
type TransactionInput struct {
	Amount   float64 `json:"amount"`
	Remark   string  `json:"remark"`
	Password string  `json:"password,omitempty"`
}

// Recharge 会员充值（需要密码验证）
func Recharge(c *gin.Context) {
	id := c.Param("id")
	var member models.Member
	if err := database.DB.First(&member, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会员不存在"})
		return
	}

	var input TransactionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证充值密码
	if input.Password != rechargePassword {
		c.JSON(http.StatusForbidden, gin.H{"error": "充值密码错误"})
		return
	}

	if input.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "充值金额必须大于0"})
		return
	}

	// 更新余额
	member.Balance += input.Amount
	database.DB.Save(&member)

	// 创建交易记录
	tx := models.Transaction{
		MemberID: member.ID,
		Amount:   input.Amount,
		Type:     "recharge",
		Remark:   input.Remark,
	}
	database.DB.Create(&tx)

	AddLog("充值", fmt.Sprintf("会员 %s 充值 %.2f 元", member.Name, input.Amount))

	c.JSON(http.StatusOK, gin.H{
		"message": "充值成功",
		"balance": member.Balance,
	})
}

// Deduct 会员扣费
func Deduct(c *gin.Context) {
	id := c.Param("id")
	var member models.Member
	if err := database.DB.First(&member, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "会员不存在"})
		return
	}

	var input TransactionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证扣费密码
	if input.Password != deductPassword {
		c.JSON(http.StatusForbidden, gin.H{"error": "扣费密码错误"})
		return
	}

	if input.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "扣费金额必须大于0"})
		return
	}

	if member.Balance < input.Amount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "余额不足"})
		return
	}

	// 更新余额
	member.Balance -= input.Amount
	database.DB.Save(&member)

	// 创建交易记录
	tx := models.Transaction{
		MemberID: member.ID,
		Amount:   input.Amount,
		Type:     "deduction",
		Remark:   input.Remark,
	}
	database.DB.Create(&tx)

	AddLog("扣费", fmt.Sprintf("会员 %s 扣费 %.2f 元", member.Name, input.Amount))

	c.JSON(http.StatusOK, gin.H{
		"message": "扣费成功",
		"balance": member.Balance,
	})
}

// GetTransactions 获取会员交易记录（分页）
func GetTransactions(c *gin.Context) {
	id := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var transactions []models.Transaction
	var total int64

	db := database.DB.Where("member_id = ?", id)
	db.Model(&models.Transaction{}).Count(&total)

	offset := (page - 1) * pageSize
	db.Order("created_at desc").Offset(offset).Limit(pageSize).Find(&transactions)

	c.JSON(http.StatusOK, gin.H{
		"data":      transactions,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
