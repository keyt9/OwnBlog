<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()
</script>

<template>
  <div class="max-w-[560px] mx-auto px-6 py-20 text-center">
    <a-result status="404" title="404" sub-title="这个页面不存在，可能是链接过期或文章被删了">
      <template #extra>
        <a-button type="primary" @click="router.push('/')">回首页</a-button>
      </template>
    </a-result>
  </div>
</template>
