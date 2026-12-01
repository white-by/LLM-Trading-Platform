package api

import (
	"net/http"
	"trade/service"
	"trade/types"

	"github.com/gin-gonic/gin"
)

// ai chat
func ChatHandler(c *gin.Context) {
	var req types.ChatRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "参数错误",
		})
		return
	}

	answer, err := service.Chat(req.Question)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "服务错误",
		})
		return
	}

	c.JSON(http.StatusOK, types.ChatResponse{
		Answer: answer,
	})
}

// ai生成
func GenerateDescHandler(c *gin.Context) {
	var req types.GenerateDescReq

	// 1. 解析参数
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}

	// 2. 调用 service
	desc, err := service.GenerateDesc(req.Title, req.Category, req.Content)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": 500,
			"msg":  "AI生成失败",
		})
		return
	}

	// 3. 返回结果
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "success",
		"data": gin.H{
			"description": desc,
		},
	})
}
