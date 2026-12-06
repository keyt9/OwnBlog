import { request, token } from '@/utils/request'
import type { Author, LoginResult } from '@/types/api'

export interface CaptchaResult {
  captchaId: string
  imageBase64: string
  expiresIn: number
}

export interface RegisterPayload {
  username: string
  email: string
  password: string
  nickname?: string
  captchaId: string
  captchaAnswer: string
}

export const authenticationApi = {
  async login(account: string, password: string): Promise<LoginResult> {
    const data = await request<LoginResult>({
      method: 'POST',
      url: '/sessions/create',
      data: { account, password },
    })
    token.set(data.accessToken, data.refreshToken)
    return data
  },

  // 验证码答案只存服务端 Redis，这里拿到的只有 id 和图片
  captcha: () => request<CaptchaResult>({ method: 'POST', url: '/captcha/create' }),

  // 注册成功不返回 token，前端跳登录页
  register: (payload: RegisterPayload) =>
    request<{ user: Author; permissions: string[] }>({
      method: 'POST',
      url: '/users/create',
      data: payload,
    }),

  profile: () =>
    request<{ user: Author; permissions: string[] }>({ method: 'POST', url: '/users/profile' }),
}
