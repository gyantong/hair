package handlers

import (
	"net/http"

	"hair/database"
	"hair/models"

	"github.com/gin-gonic/gin"
)

// GetSettings 获取系统设置
func GetSettings(c *gin.Context) {
	var settings models.SystemSetting
	database.DB.First(&settings)
	c.JSON(http.StatusOK, settings)
}

// UpdateSettings 更新系统设置
func UpdateSettings(c *gin.Context) {
	var settings models.SystemSetting
	database.DB.First(&settings)

	var input struct {
		Phone            string  `json:"phone"`
		Email            string  `json:"email"`
		DefaultDeduction float64 `json:"default_deduction"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	settings.Phone = input.Phone
	settings.Email = input.Email
	settings.DefaultDeduction = input.DefaultDeduction
	database.DB.Save(&settings)

	AddLog("修改设置", "修改系统设置")

	c.JSON(http.StatusOK, settings)
}
