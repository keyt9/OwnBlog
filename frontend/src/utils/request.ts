import axios, { AxiosError, type AxiosInstance } from 'axios'
import type { Problem } from '@/types/api'

const TOKEN_KEY = 'ownblog.accessToken'

/**
 * 全站只有一个请求实例。后端是"统一 POST + JSON body"，
 * 但 api 层仍然按语义显式声明 method，便于将来放开 RESTful。
 * baseURL 读环境变量 VITE_API_BASE，缺省回退 /api/v1（由 Vite 代理转发）。
 */
const http: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE ?? '/api/v1',
  timeout: 15000,
  headers: { 'Content-Type': 'application/json' },
})

// 写操作集合：只有这些方法需要补幂等键（改按 method 判断，不再靠 URL 正则）
const WRITE_METHODS = new Set(['POST', 'PUT', 'PATCH', 'DELETE'])

http.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  // 幂等键：写操作自动补，业务代码不用管；首次 201、重复 200 由后端保证
  const method = (config.method ?? 'get').toUpperCase()
  if (WRITE_METHODS.has(method) && !config.headers['Idempotency-Key']) {
    config.headers['Idempotency-Key'] = crypto.randomUUID()
  }
  return config
})

/** 把任何失败归一成前端错误形状。后端错误体是 { error: string }，状态码走 HTTP。 */
export function toProblem(err: unknown): Problem {
  // 拦截器已经转换过的直接返回，否则会二次包装成"未知错误"——这个坑踩过一次
  if (err && typeof err === 'object' && 'title' in err && 'status' in err) {
    return err as Problem
  }
  if (axios.isAxiosError(err)) {
    const ax = err as AxiosError<{ error?: string; message?: string }>
    const status = ax.response?.status ?? 0
    if (status) {
      const body = ax.response?.data
      const msg = (body && typeof body === 'object' && (body.error || body.message)) || ''
      return { title: msg || '请求失败', status }
    }
    if (ax.code === 'ECONNABORTED') {
      return { title: '请求超时', status: 408 }
    }
    return { title: '网络异常，请稍后重试', status: 0 }
  }
  return { title: '未知错误', status: 0 }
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

export type HttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'

export interface RequestOptions {
  method?: HttpMethod
  url: string
  data?: unknown
  params?: Record<string, unknown>
  headers?: Record<string, string>
  timeout?: number
}

/**
 * 唯一的请求出口。api 层每个方法都显式传 method，读代码时一眼能看出语义。
 * 默认 POST：后端绝大多数动作都是 POST + JSON body。
 */
export async function request<T>(opts: RequestOptions): Promise<T> {
  const { method = 'POST', url, data, params, headers, timeout } = opts
  const { data: res } = await http.request<T>({ method, url, data, params, headers, timeout })
  return res
}

/** 便捷封装：等价于 request({ method: 'POST', url, data: body })。 */
export function post<T>(url: string, body: unknown = {}): Promise<T> {
  return request<T>({ method: 'POST', url, data: body })
}

/** 文件上传：multipart，超时放长。仍走统一出口，保持风格一致。 */
export function upload<T>(url: string, file: File): Promise<T> {
  const form = new FormData()
  form.append('file', file)
  return request<T>({
    method: 'POST',
    url,
    data: form,
    headers: { 'Content-Type': 'multipart/form-data' },
    timeout: 60000,
  })
}

export default http
