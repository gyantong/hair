package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"hair/database"
	"hair/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

//go:embed all:frontend/dist
var frontendFS embed.FS

func main() {
	// 初始化数据库
	database.Init()

	// 启动定时备份任务
	handlers.InitCronJobs()

	// 创建 Gin 引擎
	r := gin.Default()

	// 跨域配置
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	}))

	// API 路由
	api := r.Group("/api")
	{
		// 会员管理
		api.GET("/members", handlers.GetMembers)
		api.POST("/members", handlers.CreateMember)
		api.GET("/members/:id", handlers.GetMember)
		api.PUT("/members/:id", handlers.UpdateMember)
		api.POST("/members/:id/delete", handlers.DeleteMember)

		// 充值/扣费
		api.POST("/members/:id/recharge", handlers.Recharge)
		api.POST("/members/:id/deduct", handlers.Deduct)
		api.GET("/members/:id/transactions", handlers.GetTransactions)

		// 系统设置
		api.GET("/settings", handlers.GetSettings)
		api.PUT("/settings", handlers.UpdateSettings)

		// 数据统计
		api.GET("/stats", handlers.GetStats)

		// 系统日志
		api.GET("/logs", handlers.GetLogs)

		// 数据备份
		api.POST("/backup", handlers.ManualBackup)
		api.POST("/backup/send-email", handlers.ManualSendEmail)
		api.GET("/backup/download", handlers.DownloadBackup)

		// 数据恢复
		api.POST("/restore", handlers.RestoreFromExcel)
	}

	// 嵌入前端静态文件（打包进二进制，无需额外文件）
	distFS, _ := fs.Sub(frontendFS, "frontend/dist")
	r.NoRoute(spaHandler(distFS))

	// 启动后自动打开浏览器
	go func() {
		time.Sleep(1 * time.Second)
		openBrowser("http://localhost:8601")
	}()

	log.Println("服务器启动在 http://localhost:8601")
	r.Run(":8601")
}

// openBrowser 自动打开浏览器
func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		fmt.Println("请手动打开浏览器访问:", url)
	}
}

// spaHandler 处理前端 SPA 路由和静态文件
func spaHandler(distFS fs.FS) gin.HandlerFunc {
	fileServer := http.FileServer(http.FS(distFS))
	return func(c *gin.Context) {
		path := strings.TrimPrefix(c.Request.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}
		// 尝试提供静态文件
		if _, err := fs.Stat(distFS, path); err == nil {
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}
		// SPA 回退：返回 index.html
		data, err := fs.ReadFile(distFS, "index.html")
		if err != nil {
			c.String(500, "Internal Server Error")
			return
		}
		c.Data(200, "text/html; charset=utf-8", data)
	}
}
