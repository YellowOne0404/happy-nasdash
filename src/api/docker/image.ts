import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({
    url: '/docker/image/getList',
  })
}

export function pull<T>(image: string) {
  return post<T>({
    url: '/docker/image/pull',
    data: { image },
  })
}

export function remove<T>(id: string, force: boolean) {
  return post<T>({
    url: '/docker/image/remove',
    data: { id, force },
  })
}
