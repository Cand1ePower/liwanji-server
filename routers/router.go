package routers

import (
	"github.com/gin-gonic/gin"

	"go_flight/controllers"
	"go_flight/middlewares"
)

// SetupRouter registers routes and middlewares.
func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middlewares.CORSMiddleware())
	r.Static("/download", "./static")

	api := r.Group("/api")
	{
		// 认证相关接口
		api.POST("/auth/send_code", controllers.SendCode)
		api.POST("/auth/register", controllers.Register)
		api.POST("/auth/login", controllers.Login)
		api.POST("/auth/send_reset_code", controllers.SendResetCode)
		api.POST("/auth/reset_password", controllers.ResetPassword)

		// 用户相关接口
		api.POST("/user/update", controllers.UpdateUser)

		// 应用相关接口
		api.POST("/app/check_update", controllers.CheckAppUpdate)
		api.GET("/system/check_update", controllers.CheckUpdate)
		api.GET("/resonance/stats", controllers.GetResonanceStats)
		api.POST("/log/upload", controllers.UploadLog)
		api.POST("/log/delete", controllers.DeleteLog)
		api.POST("/analyze", controllers.Analyze)
		api.GET("/log/list", controllers.GetGlobalLogs)
	}

	return r
}
