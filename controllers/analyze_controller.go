package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Analyze handles POST /api/analyze and returns a mock analysis result.
func Analyze(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": "后端模拟分析结果：训练表现优秀！",
	})
}








