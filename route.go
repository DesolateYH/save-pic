package main

import (
	"github.com/gin-gonic/gin"
)

func initRoute(r *gin.Engine) {
	r.POST("/pic", CreatePic)
}
