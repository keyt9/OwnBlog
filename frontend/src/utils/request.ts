import axios, { AxiosError, type AxiosInstance } from 'axios'
import type { Problem } from '@/types/api'

const TOKEN_KEY = 'ownblog.accessToken'

/**
 * 全站只有一个 post()：后端是"统一 POST + JSON body"，
 * 所以前端不需要记每个接口用什么方法，也不会出现 GET 带 body 的怪事。
 */
const http: AxiosInstance = axios.create({
  baseURL: '/api/v1',
  timeout: 15000,
  headers: { 'Content-Type': 'application/json' },
})

http.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  // 幂等键：写操作自动补，业务代码不用管
  const path = config.url ?? ''
  const isWrite = /\/(create|update|delete|like|unlike|publish|unpublish)$/.test(path)
  if (isWrite && !config.headers['Idempotency-Key']) {
    config.headers['Idempotency-Key'] = crypto.randomUUID()
  }
  return config
})

/** 把任何失败都归一成 Problem，组件里只处理一种错误形状。 */
export function toProblem(err: unknown): Problem {
  // 拦截器已经转换过的直接返回，否则会二次包装成"未知错误"——这个坑踩过一次
  if (err && typeof err === 'object' && 'type' in err && 'status' in err) {
    return err as Problem
  }
  if (axios.isAxiosError(err)) {
    const ax = err as AxiosError<Problem>
    if (ax.response?.data && typeof ax.response.data === 'object' && 'title' in ax.response.data) {
      return ax.response.data
    }
    if (ax.code === 'ECONNABORTED') {
      return { type: 'https://ownblog.dev/problems/timeout', title: '请求超时', status: 408 }
    }
    return {
      type: 'https://ownblog.dev/problems/network',
      title: '网络异常，请稍后重试',
      status: ax.response?.status ?? 0,
    }
  }
  return { type: 'https://ownblog.dev/problems/unknown', title: '未知错误', status: 0 }
}

http.interceptors.response.use(
  (res) => res,
  (err: unknown) => {
    const problem = toProblem(err)
    // 401 只清凭证，不做跳转——跳转交给路由守卫，避免在公共页把人踢走
    if (problem.status === 401) {
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem('ownblog.refreshToken')
    }
    return Promise.reject(problem)
  },
)

export const token = {
  get: () => localStorage.getItem(TOKEN_KEY),
  set: (access: string, refresh: string) => {
    localStorage.setItem(TOKEN_KEY, access)
    localStorage.setItem('ownblog.refreshToken', refresh)
  },
  clear: () => {
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem('ownblog.refreshToken')
  },
}

/** 唯一的请求出口。所有 api 函数都走它。 */
export async function post<T>(url: string, body: unknown = {}): Promise<T> {
  const { data } = await http.post<T>(url, body)
  return data
}

export async function upload<T>(url: string, file: File): Promise<T> {
  const form = new FormData()
  form.append('file', file)
  const { data } = await http.post<T>(url, form, {
    headers: { 'Content-Type': 'multipart/form-data' },
    timeout: 60000,
  })
  return data
}

export default http
