<script setup lang="ts">
import { RouterView } from 'vue-router'
import zhCN from 'ant-design-vue/es/locale/zh_CN'
import { theme } from 'ant-design-vue'

/**
 * AntD 主题：颜色与 CSS 变量对齐（--c-primary 等），改一处两边一起变。
 * 色值只在这里出现一次，不要散进组件。
 */
const antdTheme = {
  token: {
    colorPrimary: '#2a4ac4',
    colorBgBase: '#fbfaf8',
    colorTextBase: '#1c1b19',
    colorBorder: '#e2ded6',
    borderRadius: 8,
    fontSize: 14,
    fontFamily:
      "-apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif",
  },
  algorithm: theme.defaultAlgorithm,
}
</script>

<template>
  <a-config-provider :locale="zhCN" :theme="antdTheme">
    <RouterView />
  </a-config-provider>
</template>
