<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { useUserStore } from '@/stores/user'
import { authenticationApi } from '@/api/authentication'
import { toProblem } from '@/utils/request'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const isRegister = computed(() => route.query.mode === 'register')

// —— 登录 ——
const account = ref('')
const password = ref('')
const submitting = ref(false)
const errTitle = ref('')

// —— 注册 ——
const form = ref({
  username: '',
  email: '',
  password: '',
  nickname: '',
  captchaAnswer: '',
})
const captchaId = ref('')
const captchaSrc = ref('')
const captchaLoading = ref(false)

async function loadCaptcha() {
  captchaLoading.value = true
  try {
    const res = await authenticationApi.captcha()
    captchaId.value = res.captchaId
    captchaSrc.value = res.imageBase64
    form.value.captchaAnswer = ''
  } catch (e) {
    const p = toProblem(e)
    errTitle.value = p.detail || p.title
  } finally {
    captchaLoading.value = false
  }
}

function switchMode(register: boolean) {
  errTitle.value = ''
  router.replace({ path: '/login', query: register ? { mode: 'register' } : {} })
}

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

async function submitRegister() {
  if (submitting.value) return
  submitting.value = true
  errTitle.value = ''
  try {
    await authenticationApi.register({
      username: form.value.username.trim(),
      email: form.value.email.trim(),
      password: form.value.password,
      nickname: form.value.nickname.trim(),
      captchaId: captchaId.value,
      captchaAnswer: form.value.captchaAnswer.trim(),
    })
    message.success('注册成功，请登录')
    account.value = form.value.username.trim()
    router.replace({ path: '/login' })
  } catch (e) {
    const p = toProblem(e)
    errTitle.value = p.detail || p.title
    // 验证码是一次性的，失败后必须换一张
    await loadCaptcha()
  } finally {
    submitting.value = false
  }
}

watch(isRegister, (on) => {
  if (on) loadCaptcha()
})

onMounted(() => {
  if (isRegister.value) loadCaptcha()
})
</script>

<template>
  <div class="max-w-[420px] mx-auto px-6 py-16">
    <h1 class="text-[26px] font-semibold tracking-tight mb-1.5">
      {{ isRegister ? '注册' : '登录' }}
    </h1>
    <p class="text-sm text-ink-2 mb-6">
      {{ isRegister ? '注册后即可评论，文章需站长权限才能发布。' : '暂未开放注册时，用站长账号登录即可。' }}
    </p>

    <!-- 登录 -->
    <a-form v-if="!isRegister" layout="vertical" @submit.prevent="submit">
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

    <!-- 注册 -->
    <a-form v-else layout="vertical" @submit.prevent="submitRegister">
      <a-form-item label="用户名">
        <a-input
          v-model:value="form.username"
          size="large"
          placeholder="3–20 位字母、数字、下划线"
          autocomplete="username"
        />
      </a-form-item>

      <a-form-item label="邮箱">
        <a-input
          v-model:value="form.email"
          size="large"
          placeholder="用于找回密码"
          autocomplete="email"
        />
      </a-form-item>

      <a-form-item label="密码">
        <a-input-password
          v-model:value="form.password"
          size="large"
          placeholder="至少 8 位，含字母和数字"
          autocomplete="new-password"
        />
      </a-form-item>

      <a-form-item label="昵称（可选）">
        <a-input v-model:value="form.nickname" size="large" :maxlength="40" placeholder="不填就用用户名" />
      </a-form-item>

      <a-form-item label="图形验证码">
        <div class="flex items-center gap-3">
          <a-input
            v-model:value="form.captchaAnswer"
            size="large"
            :maxlength="4"
            placeholder="4 位数字"
            class="flex-1"
          />
          <button
            type="button"
            class="h-[54px] w-[130px] shrink-0 overflow-hidden rounded border border-line bg-surface cursor-pointer"
            :disabled="captchaLoading"
            title="看不清？点一下换一张"
            @click="loadCaptcha"
          >
            <img v-if="captchaSrc" :src="captchaSrc" alt="图形验证码" class="h-full w-full object-cover" />
            <span v-else class="text-[12px] text-ink-2">加载中…</span>
          </button>
        </div>
      </a-form-item>

      <a-alert v-if="errTitle" type="error" :message="errTitle" show-icon class="mb-4" />

      <a-button type="primary" size="large" block :loading="submitting" html-type="submit">
        注册
      </a-button>
    </a-form>

    <div class="mt-5 text-sm text-ink-2">
      <template v-if="isRegister">
        已有账号？
        <a class="cursor-pointer text-ink hover:underline" @click="switchMode(false)">去登录</a>
      </template>
      <template v-else>
        还没有账号？
        <a class="cursor-pointer text-ink hover:underline" @click="switchMode(true)">去注册</a>
      </template>
    </div>
  </div>
</template>
