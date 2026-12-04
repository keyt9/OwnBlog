import { post, token } from '@/utils/request'
import type { Author, LoginResult } from '@/types/api'

export const authApi = {
  async login(account: string, password: string): Promise<LoginResult> {
    const data = await post<LoginResult>('/sessions/create', { account, password })
    token.set(data.accessToken, data.refreshToken)
    return data
  },

  profile: () => post<{ user: Author; permissions: string[] }>('/users/profile'),
}
