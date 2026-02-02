package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go_flight/models"
)

// CheckUpdate handles GET /api/system/check_update.
func CheckUpdate(c *gin.Context) {
	platform := c.DefaultQuery("platform", "android")

	var latest models.AppVersion
	result := models.DB.Where("platform = ?", platform).
		Order("build_number desc").
		First(&latest)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "no version found",
			"data": gin.H{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "success",
		"data": latest,
	})
}
