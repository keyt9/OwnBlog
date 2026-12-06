<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import { adminCommentApi, type CommentItem } from '@/api/comment'
import { toProblem } from '@/utils/request'
import SkeletonBlock from '@/components/base/skeletonBlock.vue'

type Row = CommentItem & { postTitle?: string; postSlug?: string }

const items = ref<Row[]>([])
const loading = ref(true)
const errTitle = ref('')
const busyId = ref<number | null>(null)

const status = ref<'all' | 0 | 1 | 2>('all')
const page = ref(1)
const total = ref(0)
const perPage = 20

const filters: { key: 'all' | 0 | 1 | 2; label: string }[] = [
  { key: 0, label: '待审' },
  { key: 1, label: '已通过' },
  { key: 2, label: '已隐藏' },
  { key: 'all', label: '全部' },
]

async function load() {
  loading.value = true
  errTitle.value = ''
  try {
    const res = await adminCommentApi.list({
      status: status.value === 'all' ? undefined : status.value,
      page: page.value,
      perPage,
    })
    items.value = res.items
    total.value = res.pagination.total
  } catch (e) {
    errTitle.value = toProblem(e).title
  } finally {
    loading.value = false
  }
}

function switchStatus(key: 'all' | 0 | 1 | 2) {
  status.value = key
  page.value = 1
  load()
}

function onPageChange(p: number) {
  page.value = p
  load()
}

async function act(id: number, fn: (id: number) => Promise<unknown>) {
  busyId.value = id
  try {
    await fn(id)
    message.success('已更新')
    await load()
  } catch (e) {
    const p = toProblem(e)
    message.error(p.detail || p.title)
  } finally {
    busyId.value = null
  }
}

const statusText = (s: number) =>
  s === 1 ? '已通过' : s === 0 ? '待审' : s === 2 ? '已隐藏' : '已删除'
const statusColor = (s: number) => (s === 1 ? 'green' : s === 0 ? 'orange' : s === 2 ? 'red' : 'default')

onMounted(load)
</script>

<template>
  <div>
    <div class="mb-4">
      <h1 class="text-[22px] font-semibold tracking-tight">评论</h1>
      <p class="text-sm text-ink-2 mt-0.5">共 {{ total }} 条 · 先审后发</p>
    </div>

    <div class="flex items-center gap-2 mb-4 flex-wrap">
      <a-radio-group :value="status" button-style="solid" @update:value="switchStatus">
        <a-radio-button v-for="f in filters" :key="String(f.key)" :value="f.key">
          {{ f.label }}
        </a-radio-button>
      </a-radio-group>
      <a-button class="ml-auto" @click="load">刷新</a-button>
    </div>

    <SkeletonBlock v-if="loading" variant="text" :count="4" />

    <a-alert
      v-else-if="errTitle"
      type="error"
      show-icon
      message="加载失败"
      :description="errTitle"
      class="mb-4"
    />

    <a-card v-else-if="items.length === 0">
      <a-empty :description="status === 0 ? '没有待审评论' : '没有评论，有人在文章下留言后会出现在这里'" />
    </a-card>

    <div v-else class="flex flex-col gap-3">
      <a-card v-for="c in items" :key="c.id" size="small">
        <div class="flex gap-4 items-start">
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2 flex-wrap mb-1.5">
              <span class="font-medium text-[14px]">{{ c.author.nickname }}</span>
              <a-tag :color="statusColor(c.status)">{{ statusText(c.status) }}</a-tag>
              <span class="text-xs text-ink-2">{{ c.createdAt.slice(0, 16).replace('T', ' ') }}</span>
            </div>
            <p class="text-[14px] whitespace-pre-wrap break-words mb-1">{{ c.content }}</p>
            <p v-if="c.postTitle" class="text-xs text-ink-2 mb-0">来自：{{ c.postTitle }}</p>
          </div>

          <div class="flex flex-col gap-1 shrink-0">
            <a-button
              v-if="c.status !== 1"
              type="link"
              size="small"
              :loading="busyId === c.id"
              @click="act(c.id, adminCommentApi.approve)"
            >
              通过
            </a-button>
            <a-button
              v-if="c.status !== 2"
              type="link"
              size="small"
              :loading="busyId === c.id"
              @click="act(c.id, adminCommentApi.hide)"
            >
              隐藏
            </a-button>
            <a-popconfirm
              title="删除这条评论？"
              ok-text="删除"
              cancel-text="取消"
              @confirm="act(c.id, adminCommentApi.remove)"
            >
              <a-button type="link" size="small" danger :loading="busyId === c.id">删除</a-button>
            </a-popconfirm>
          </div>
        </div>
      </a-card>

      <div v-if="total > perPage" class="flex justify-end mt-2">
        <a-pagination
          :current="page"
          :page-size="perPage"
          :total="total"
          :show-size-changer="false"
          @change="onPageChange"
        />
      </div>
    </div>
  </div>
</template>
