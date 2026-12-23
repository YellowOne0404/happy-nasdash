package dockerApiStructs

import "time"

type PostType string

const (
	Tcp  PostType = "tcp"
	Udp  PostType = "udp"
	Sctp PostType = "sctp"
)

type ContainerPort struct {
	IP          string   `json:"ip"`
	PrivatePort uint16   `json:"privatePort"`
	PublicPort  uint16   `json:"publicPort"`
	Type        PostType `json:"type"`
}

type ContainerInfo struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Image      string          `json:"image"`
	ImageID    string          `json:"imageID,omitempty"`
	Command    string          `json:"command,omitempty"`
	CreateTime string          `json:"createTime"`
	Ports      []ContainerPort `json:"ports"`
	State      string          `json:"state"`
	Status     string          `json:"status"`
}
type ContainerInfoResp struct {
	ContainerInfo
}

type ExecSwitchActionByContainerIDReq struct {
	ID     string `json:"id"`
	Action bool   `json:"action"`
}

type ContainerIDReq struct {
	ID string `json:"id"`
}

type ContainerLogsReq struct {
	ID   string `json:"id"`
	Tail int    `json:"tail"` // 读取最近多少行，0 表示全部
}

type ContainerLogsResp struct {
	Logs string `json:"logs"`
}

type ContainerRemoveReq struct {
	ID    string `json:"id"`
	Force bool   `json:"force"`
}

type ContainerInspectResp struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Image         string          `json:"image"`
	ImageID       string          `json:"imageID"`
	State         string          `json:"state"`
	CreateTime    string          `json:"createTime"`
	Command       string          `json:"command"`
	RestartPolicy string          `json:"restartPolicy"`
	NetworkMode   string          `json:"networkMode"`
	Ports         []ContainerPort `json:"ports"`
	Env           []string        `json:"env"`
	Mounts        []string        `json:"mounts"`
}

type ContainerCreateReq struct {
	Name          string   `json:"name"`
	Image         string   `json:"image"`
	Ports         []string `json:"ports"`
	Envs          []string `json:"envs"`
	Volumes       []string `json:"volumes"`
	RestartPolicy string   `json:"restartPolicy"`
	NetworkMode   string   `json:"networkMode"`
}

type ImageInfoResp struct {
	ID         string   `json:"id"`
	Tags       []string `json:"tags"`
	Size       int64    `json:"size"`
	CreateTime string   `json:"createTime"`
}

type ImagePullReq struct {
	Image string `json:"image"`
}

type ImageRemoveReq struct {
	ID    string `json:"id"`
	Force bool   `json:"force"`
}

type ContainerStats struct {
	CPUPercent   float64 `json:"cpuPercent"`
	Memory       float64 `json:"memory"`
	Cache        float64 `json:"cache"`
	IORead       float64 `json:"ioRead"`
	IOWrite      float64 `json:"ioWrite"`
	NetworkRX    float64 `json:"networkRX"`
	NetworkTX    float64 `json:"networkTX"`
	RunStatus    string  `json:"runStatus"`
	ErrorMassage string  `json:"errorMessage"`

	ShotTime time.Time `json:"shotTime"`
}
