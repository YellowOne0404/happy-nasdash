package docker

import (
	"happy-nasdash/api/api_v1"
	"happy-nasdash/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitImage(router *gin.RouterGroup) {
	apiDocker := api_v1.ApiGroupApp.ApiDocker

	r := router.Group("", middleware.LoginInterceptor, middleware.AdminInterceptor)
	{
		r.POST("/docker/image/getList", apiDocker.Image.GetList)
		r.POST("/docker/image/pull", apiDocker.Image.Pull)
		r.POST("/docker/image/remove", apiDocker.Image.Remove)
	}
}
