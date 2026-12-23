import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({
    url: '/docker/container/getList',
  })
}

export function execSwitchAction<T>(param: Docker.Container.ExecSwitchActionReq) {
  return post<T>({
    url: '/docker/container/execSwitchActionByContainerID',
    data: param,
  })
}

export function getContainerStatus<T>(containerId: string) {
  return post<T>({
    url: '/docker/container/getContainerStatus',
    data: { id: containerId },
  })
}

export function getContainersStats<T>(containerIds: string[]) {
  return post<T>({
    url: '/docker/container/getContainersStats',
    data: containerIds,
  })
}
export function getContainerIDByName(name: string) {
  return post<Docker.Container.Info>({
    url: '/docker/container/getContainerIDByName',
    data: { name },
  })
}

export function getContainerLogs(id: string, tail: number) {
  return post<Docker.Container.LogsResp>({
    url: '/docker/container/getLogs',
    data: { id, tail },
  })
}

export function getContainerInspect(id: string) {
  return post<Docker.Container.InspectInfo>({
    url: '/docker/container/getInspect',
    data: { id },
  })
}

export function removeContainer(param: Docker.Container.RemoveReq) {
  return post<void>({
    url: '/docker/container/remove',
    data: param,
  })
}

export function restartContainer(id: string) {
  return post<void>({
    url: '/docker/container/restart',
    data: { id },
  })
}

export function createContainer(param: Docker.Container.CreateReq) {
  return post<{ id: string }>({
    url: '/docker/container/create',
    data: param,
  })
}
