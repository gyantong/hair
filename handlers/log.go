package handlers

import (
	"net/http"
	"strconv"

	"hair/database"
	"hair/models"

	"github.com/gin-gonic/gin"
)

// AddLog 添加系统日志（供其他handler调用）
func AddLog(action, detail string) {
	logEntry := models.SystemLog{
		Action: action,
		Detail: detail,
	}
	database.DB.Create(&logEntry)
}

// GetLogs 获取系统日志列表（分页）
func GetLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var logs []models.SystemLog
	var total int64

	database.DB.Model(&models.SystemLog{}).Count(&total)

	offset := (page - 1) * pageSize
	database.DB.Order("created_at desc").Offset(offset).Limit(pageSize).Find(&logs)

	c.JSON(http.StatusOK, gin.H{
		"data":      logs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}
