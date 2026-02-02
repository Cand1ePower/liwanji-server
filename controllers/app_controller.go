package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type checkUpdateRequest struct {
	Platform string `json:"platform" binding:"required"`
	Version  string `json:"version" binding:"required"`
}

// CheckAppUpdate handles POST /api/app/check_update.
func CheckAppUpdate(c *gin.Context) {
	var req checkUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "invalid request body",
		})
		return
	}

	// Demo response; replace with real update lookup when ready.
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"hasUpdate": false,
		},
	})
}
