package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	// 创建Gin引擎
	r := gin.Default()

	initRoute(r)
	// 启动HTTP服务器
	r.Run(":7070")
}
