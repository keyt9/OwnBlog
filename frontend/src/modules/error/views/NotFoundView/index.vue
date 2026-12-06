<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <div class="max-w-[560px] mx-auto px-6 py-20 text-center">
    <a-result status="404" title="404" sub-title="这个页面不存在，可能是链接过期或文章被删了">
      <template #extra>
        <RouterLink to="/">
          <a-button type="primary">回首页</a-button>
        </RouterLink>
      </template>
    </a-result>
  </div>
</template>
