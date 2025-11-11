package main

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 创建Gin引擎
	r := gin.Default()

	// 应用CORS中间件
	// 配置 CORS 中间件
	r.Use(cors.New(cors.Config{
		//AllowOrigins: srvCfg.GetStringSlice("cros"),
		AllowOriginFunc: func(origin string) bool {
			return true
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 加载web目录的静态文件
	r.Static("/", "./web")

	// 启动服务器，监听8080端口
	if err := r.Run(":8081"); err != nil {
		panic(err)
	}
}

func init() {
	// 读取配置srv.toml

}
