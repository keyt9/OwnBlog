import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { authenticationApi } from '@/api/authentication'
import { token } from '@/utils/request'
import type { Author } from '@/types/api'

/**
 * 用户 store。只放"全局都要用"的东西：
 * 登录态、当前用户、权限码。别把列表数据塞进来。
 */
export const useUserStore = defineStore('user', () => {
  const user = ref<Author | null>(null)
  const permissions = ref<string[]>([])
  const loggedIn = computed(() => Boolean(token.get()))

  async function login(account: string, password: string) {
    const res = await authenticationApi.login(account, password)
    user.value = res.user
    permissions.value = res.permissions
    return res
  }

  async function fetchProfile() {
    if (!token.get()) return
    try {
      const res = await authenticationApi.profile()
      user.value = res.user
      permissions.value = res.permissions
    } catch {
      // 凭证失效就在拦截器里清掉了，这里静默降级为未登录
      user.value = null
      permissions.value = []
    }
  }

  function logout() {
    token.clear()
    user.value = null
    permissions.value = []
  }

  /** 按能力判断，不按角色名判断 —— 以后加角色不用改前端。 */
  function hasPerm(code: string) {
    return permissions.value.includes(code)
  }

  return { user, permissions, loggedIn, login, fetchProfile, logout, hasPerm }
})
