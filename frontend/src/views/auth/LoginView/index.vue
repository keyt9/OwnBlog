<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { useUserStore } from '@/stores/user'
import { toProblem } from '@/utils/request'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const account = ref('')
const password = ref('')
const submitting = ref(false)
const errTitle = ref('')

async function submit() {
  if (submitting.value) return
  submitting.value = true
  errTitle.value = ''
  try {
    await userStore.login(account.value.trim(), password.value)
    message.success('登录成功')
    // vue-router 5 起 query 值归一为数组，两种形状都要兼容
    const raw = route.query.redirect
    const redirect = Array.isArray(raw) ? (raw[0] ?? '/') : (raw ?? '/')
    router.replace(redirect)
  } catch (e) {
    const p = toProblem(e)
    errTitle.value = p.detail || p.title
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="max-w-[420px] mx-auto px-6 py-16">
    <h1 class="text-[26px] font-semibold tracking-tight mb-1.5">登录</h1>
    <p class="text-sm text-ink-2 mb-6">暂未开放注册时，用站长账号登录即可。</p>

    <a-form layout="vertical" @submit.prevent="submit">
      <a-form-item label="账号或邮箱">
        <a-input v-model:value="account" size="large" autocomplete="username" allow-clear />
      </a-form-item>

      <a-form-item label="密码">
        <a-input-password v-model:value="password" size="large" autocomplete="current-password" />
      </a-form-item>

      <a-alert v-if="errTitle" type="error" :message="errTitle" show-icon class="mb-4" />

      <a-button type="primary" size="large" block :loading="submitting" html-type="submit">
        登录
      </a-button>
    </a-form>
  </div>
</template>
