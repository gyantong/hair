package handlers

import (
	"net/http"

	"hair/database"
	"hair/models"

	"github.com/gin-gonic/gin"
)

// GetStats 获取统计数据
func GetStats(c *gin.Context) {
	var memberCount int64
	database.DB.Model(&models.Member{}).Count(&memberCount)

	var totalRecharge float64
	database.DB.Model(&models.Transaction{}).
		Where("type = ?", "recharge").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&totalRecharge)

	var totalDeduction float64
	database.DB.Model(&models.Transaction{}).
		Where("type = ?", "deduction").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&totalDeduction)

	var totalBalance float64
	database.DB.Model(&models.Member{}).
		Select("COALESCE(SUM(balance), 0)").
		Scan(&totalBalance)

	// 今日新增会员数
	var todayNewMembers int64
	database.DB.Model(&models.Member{}).
		Where("DATE(created_at) = DATE('now', 'localtime')").
		Count(&todayNewMembers)

	// 今日充值金额
	var todayRecharge float64
	database.DB.Model(&models.Transaction{}).
		Where("type = ? AND DATE(created_at) = DATE('now', 'localtime')", "recharge").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&todayRecharge)

	// 今日扣费金额
	var todayDeduction float64
	database.DB.Model(&models.Transaction{}).
		Where("type = ? AND DATE(created_at) = DATE('now', 'localtime')", "deduction").
		Select("COALESCE(SUM(amount), 0)").
		Scan(&todayDeduction)

	c.JSON(http.StatusOK, gin.H{
		"member_count":     memberCount,
		"total_recharge":   totalRecharge,
		"total_deduction":  totalDeduction,
		"total_balance":    totalBalance,
		"today_new_members": todayNewMembers,
		"today_recharge":   todayRecharge,
		"today_deduction":  todayDeduction,
	})
}
