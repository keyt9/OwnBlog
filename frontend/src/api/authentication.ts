import { request, token } from '@/utils/request'
import type { Author, LoginResult } from '@/types/api'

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

  profile: () =>
    request<{ user: Author; permissions: string[] }>({ method: 'POST', url: '/users/profile' }),
}
