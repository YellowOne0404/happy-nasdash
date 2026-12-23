package api_v1

import (
	"happy-nasdash/api/api_v1/docker"
	"happy-nasdash/api/api_v1/panel"
	"happy-nasdash/api/api_v1/system"
)

type ApiGroup struct {
	ApiSystem system.ApiSystem // 系统功能api
	ApiPanel  panel.ApiPanel
	ApiDocker docker.ApiDockerGroup
}

var ApiGroupApp = new(ApiGroup)
