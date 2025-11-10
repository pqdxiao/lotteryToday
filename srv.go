package main

import (
	"github.com/gin-gonic/gin"
)

// CORSMiddleware 设置CORS中间件
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 允许所有来源
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		// 允许的HTTP方法
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// 允许的请求头
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		// 允许凭证
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		// 预检请求的有效期
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")

		// 处理预检请求
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}

		// 继续处理请求
		c.Next()
	}
}

func main() {
	// 创建Gin引擎
	r := gin.Default()

	// 应用CORS中间件
	r.Use(CORSMiddleware())

	// 加载web目录的静态文件
	r.Static("/", "./web")

	// 启动服务器，监听8080端口
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
