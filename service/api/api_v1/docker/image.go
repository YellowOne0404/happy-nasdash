package docker

import (
	"happy-nasdash/api/api_v1/common/apiData/dockerApiStructs"
	"happy-nasdash/api/api_v1/common/apiReturn"
	"happy-nasdash/lib/cmn"
	"happy-nasdash/lib/docker"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type Image struct {
}

// 镜像列表
func (a *Image) GetList(c *gin.Context) {
	client, err := docker.NewClient()
	if err != nil {
		apiReturn.ErrorDockerClientFail(c, err.Error())
		return
	}
	defer client.Close()

	list, err := client.ListImages()
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}

	resp := []dockerApiStructs.ImageInfoResp{}
	for _, v := range list {
		tags := []string{}
		if len(v.RepoTags) > 0 && v.RepoTags[0] != "<none>:<none>" {
			tags = v.RepoTags
		}
		resp = append(resp, dockerApiStructs.ImageInfoResp{
			ID:         v.ID,
			Tags:       tags,
			Size:       v.Size,
			CreateTime: time.Unix(v.Created, 0).Format(cmn.TimeFormatMode1),
		})
	}

	apiReturn.SuccessListData(c, resp, 0)
}

// 拉取镜像
func (a *Image) Pull(c *gin.Context) {
	req := dockerApiStructs.ImagePullReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if req.Image == "" {
		apiReturn.ErrorParamFomat(c, "image is required")
		return
	}

	client, err := docker.NewClient()
	if err != nil {
		apiReturn.ErrorDockerClientFail(c, err.Error())
		return
	}
	defer client.Close()

	if err := client.PullImage(req.Image, true); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}

// 删除镜像
func (a *Image) Remove(c *gin.Context) {
	req := dockerApiStructs.ImageRemoveReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	client, err := docker.NewClient()
	if err != nil {
		apiReturn.ErrorDockerClientFail(c, err.Error())
		return
	}
	defer client.Close()

	if err := client.RemoveImage(req.ID, req.Force); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)
}
