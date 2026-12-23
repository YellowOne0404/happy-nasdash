package docker

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strconv"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/docker/go-connections/nat"
)

type Client struct {
	cli *client.Client
}

func NewClient() (Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return Client{}, err
	}

	return Client{
		cli: cli,
	}, nil
}

func NewDockerClient() (*client.Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return cli, nil
}

func (c Client) Close() {
	_ = c.cli.Close()
}

func (c Client) ListAllContainers() ([]types.Container, error) {
	var (
		options container.ListOptions
	)
	options.All = true
	containers, err := c.cli.ContainerList(context.Background(), options)
	if err != nil {
		return nil, err
	}
	return containers, nil
}

func (c Client) ListContainersByName(names []string) ([]types.Container, error) {
	var (
		options  container.ListOptions
		namesMap = make(map[string]bool)
		res      []types.Container
	)
	options.All = true
	if len(names) > 0 {
		var array []filters.KeyValuePair
		for _, n := range names {
			namesMap["/"+n] = true
			array = append(array, filters.Arg("name", n))
		}
		options.Filters = filters.NewArgs(array...)
	}
	containers, err := c.cli.ContainerList(context.Background(), options)
	if err != nil {
		return nil, err
	}
	for _, con := range containers {
		if _, ok := namesMap[con.Names[0]]; ok {
			res = append(res, con)
		}
	}
	return res, nil
}

func (c Client) GetContainerByName(name string) (types.Container, error) {
	var (
		options container.ListOptions
		res     types.Container
	)
	options.All = true
	containers, err := c.cli.ContainerList(context.Background(), options)
	if err != nil {
		return res, err
	}
	for _, con := range containers {
		if con.Names[0] == "/"+name {
			res = con
			return res, nil
		}
	}
	return res, errors.New("not found")
}

func (c Client) CreateNetwork(name string) error {
	_, err := c.cli.NetworkCreate(context.Background(), name, types.NetworkCreate{
		Driver: "bridge",
	})
	return err
}

func (c Client) DeleteImage(imageID string) error {
	if _, err := c.cli.ImageRemove(context.Background(), imageID, types.ImageRemoveOptions{Force: true}); err != nil {
		return err
	}
	return nil
}

func (c Client) InspectContainer(containerID string) (types.ContainerJSON, error) {
	return c.cli.ContainerInspect(context.Background(), containerID)
}

func (c Client) PullImage(imageName string, force bool) error {
	if !force {
		exist, err := c.CheckImageExist(imageName)
		if err != nil {
			return err
		}
		if exist {
			return nil
		}
	}
	if _, err := c.cli.ImagePull(context.Background(), imageName, types.ImagePullOptions{}); err != nil {
		return err
	}
	return nil
}

func (c Client) GetImageIDByName(imageName string) (string, error) {
	filter := filters.NewArgs()
	filter.Add("reference", imageName)
	list, err := c.cli.ImageList(context.Background(), types.ImageListOptions{
		Filters: filter,
	})
	if err != nil {
		return "", err
	}
	if len(list) > 0 {
		return list[0].ID, nil
	}
	return "", nil
}

func (c Client) CheckImageExist(imageName string) (bool, error) {
	filter := filters.NewArgs()
	filter.Add("reference", imageName)
	list, err := c.cli.ImageList(context.Background(), types.ImageListOptions{
		Filters: filter,
	})
	if err != nil {
		return false, err
	}
	return len(list) > 0, nil
}

func (c Client) NetworkExist(name string) bool {
	var options types.NetworkListOptions
	options.Filters = filters.NewArgs(filters.Arg("name", name))
	networks, err := c.cli.NetworkList(context.Background(), options)
	if err != nil {
		return false
	}
	return len(networks) > 0
}

func (c Client) ContainerLogs(containerID string, tail int) (string, error) {
	info, err := c.InspectContainer(containerID)
	if err != nil {
		return "", err
	}

	options := container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       strconv.Itoa(tail),
	}
	reader, err := c.cli.ContainerLogs(context.Background(), containerID, options)
	if err != nil {
		return "", err
	}
	defer reader.Close()

	// TTY 容器日志为原始流，非 TTY 为多路复用帧流
	if info.Config != nil && info.Config.Tty {
		data, err := io.ReadAll(reader)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}

	var outBuf, errBuf bytes.Buffer
	if _, err := stdcopy.StdCopy(&outBuf, &errBuf, reader); err != nil {
		return "", err
	}
	return outBuf.String() + errBuf.String(), nil
}

func (c Client) RestartContainer(containerID string) error {
	return c.cli.ContainerRestart(context.Background(), containerID, container.StopOptions{})
}

func (c Client) RemoveContainer(containerID string, force bool) error {
	return c.cli.ContainerRemove(context.Background(), containerID, types.ContainerRemoveOptions{Force: force})
}

type CreateContainerParams struct {
	Image         string
	Name          string
	Ports         []string // "host:container/tcp" 或 "container/tcp"
	Envs          []string // "KEY=VALUE"
	Volumes       []string // "host:container"
	RestartPolicy string   // no | always | on-failure | unless-stopped
	NetworkMode   string   // bridge | host | none
}

func (c Client) CreateContainer(p CreateContainerParams) (string, error) {
	ctx := context.Background()

	if ok, err := c.CheckImageExist(p.Image); err != nil {
		return "", err
	} else if !ok {
		if _, err := c.cli.ImagePull(ctx, p.Image, types.ImagePullOptions{}); err != nil {
			return "", err
		}
	}

	portSet, portMap, err := nat.ParsePortSpecs(p.Ports)
	if err != nil {
		return "", err
	}

	config := &container.Config{
		Image:        p.Image,
		Env:          p.Envs,
		ExposedPorts: portSet,
	}

	restartPolicyName := container.RestartPolicyMode(p.RestartPolicy)
	if restartPolicyName == "" {
		restartPolicyName = container.RestartPolicyDisabled
	}

	hostConfig := &container.HostConfig{
		PortBindings:  portMap,
		Binds:         p.Volumes,
		RestartPolicy: container.RestartPolicy{Name: restartPolicyName},
		NetworkMode:   container.NetworkMode(p.NetworkMode),
	}

	resp, err := c.cli.ContainerCreate(ctx, config, hostConfig, nil, nil, p.Name)
	if err != nil {
		return "", err
	}

	if err := c.cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return resp.ID, err
	}

	return resp.ID, nil
}

func (c Client) ListImages() ([]types.ImageSummary, error) {
	return c.cli.ImageList(context.Background(), types.ImageListOptions{})
}

func (c Client) RemoveImage(imageID string, force bool) error {
	_, err := c.cli.ImageRemove(context.Background(), imageID, types.ImageRemoveOptions{Force: force})
	return err
}
