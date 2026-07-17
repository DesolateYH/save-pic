package main

import (
	"encoding/base64"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
	"strings"
	"time"
)

type CreatePicReq struct {
	Base64 string `json:"base_64"`
}

func CreatePic(c *gin.Context) {
	var req CreatePicReq
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	err = SavePicToLocal(req.Base64)
	if err != nil {
		c.String(http.StatusInternalServerError, err.Error())
		return
	}

	c.String(http.StatusCreated, "ok")
}

func SavePicToLocal(base64Data string) error {
	nowTime := time.Now().Format("2006-01-02-15-04-05")

	// 解码Base64数据
	data, err := base64.StdEncoding.DecodeString(extractBase64Data(base64Data))
	if err != nil {
		fmt.Println("解码Base64数据失败:", err)
		return err
	}

	// 创建图片文件
	file, err := os.Create(nowTime + ".jpg")
	if err != nil {
		fmt.Println("创建图片文件失败:", err)
		return err
	}
	defer file.Close()

	// 将解码后的数据写入文件
	_, err = file.Write(data)
	if err != nil {
		fmt.Println("写入文件失败:", err)
		return err
	}

	//fmt.Println("图片保存成功")
	return nil
}

// 提取Base64数据部分
func extractBase64Data(base64String string) string {
	parts := strings.Split(base64String, ",")
	if len(parts) == 2 {
		return parts[1]
	}
	return base64String
}
