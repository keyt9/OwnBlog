<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import type { TableColumnsType } from 'ant-design-vue'
import { adminPostApi } from '@/api/admin'
import type { ListQuery, PostListItem, PostStatus } from '@/types/api'
import { toProblem } from '@/utils/request'

const router = useRouter()

const items = ref<PostListItem[]>([])
const loading = ref(false)
const status = ref<'all' | PostStatus>('all')
const page = ref(1)
const perPage = 10
const total = ref(0)

const filters: { key: 'all' | PostStatus; label: string }[] = [
  { key: 'all', label: '全部' },
  { key: 1, label: '已发布' },
  { key: 0, label: '草稿' },
  { key: 2, label: '归档' },
]

async function load() {
  loading.value = true
  const q: ListQuery = { page: page.value, perPage, withTotal: true }
  if (status.value !== 'all') q.status = status.value
  try {
    const res = await adminPostApi.list(q)
    items.value = res.items ?? []
    total.value = res.pagination.total ?? 0
  } catch (e) {
    message.error(toProblem(e).title)
  } finally {
    loading.value = false
  }
}

function switchStatus(key: 'all' | PostStatus) {
  status.value = key
  page.value = 1
  load()
}

async function togglePublish(p: PostListItem) {
  try {
    if (p.status === 1) await adminPostApi.unpublish(p.id)
    else await adminPostApi.publish(p.id)
    message.success(p.status === 1 ? '已下线' : '已发布')
    await load()
  } catch (e) {
    message.error(toProblem(e).title)
  }
}

async function remove(p: PostListItem) {
  try {
    await adminPostApi.remove(p.id)
    message.success('已移入回收站')
    await load()
  } catch (e) {
    message.error(toProblem(e).title)
  }
}

const statusMeta = (s: PostStatus) =>
  s === 1
    ? { text: '已发布', color: 'green' }
    : s === 0
      ? { text: '草稿', color: 'orange' }
      : { text: '归档', color: 'default' }

const columns: TableColumnsType = [
  {
    title: '标题',
    key: 'title',
    ellipsis: true,
    customRender: ({ record }) => {
      const p = record as PostListItem
      return h('div', [
        h('div', { class: 'truncate max-w-[380px]' }, p.title),
        h('div', { class: 'text-[12px] text-ink-2' }, `/posts/${p.slug}`),
      ])
    },
  },
  {
    title: '状态',
    key: 'status',
    width: 90,
    customRender: ({ record }) => {
      const m = statusMeta((record as PostListItem).status)
      return h('a-tag', { color: m.color }, () => m.text)
    },
  },
  { title: '阅读', key: 'readingTime', width: 90, customRender: ({ record }) => `${(record as PostListItem).readingTime} 分钟` },
  {
    title: '更新时间',
    key: 'updatedAt',
    width: 120,
    customRender: ({ record }) => {
      const v = (record as PostListItem).updatedAt
      return v ? v.slice(0, 10) : '—'
    },
  },
  {
    title: '操作',
    key: 'actions',
    width: 190,
    align: 'right',
    customRender: ({ record }) => {
      const p = record as PostListItem
      return h('div', { class: 'flex justify-end gap-1' }, [
        h('a-button', { type: 'link', size: 'small', onClick: () => router.push(`/admin/posts/${p.id}/edit`) }, () => '编辑'),
        h('a-button', { type: 'link', size: 'small', onClick: () => togglePublish(p) }, () =>
          p.status === 1 ? '下线' : '发布',
        ),
        h(
          'a-popconfirm',
          { title: `删除《${p.title}》？会进回收站，30 天后才真正清除。`, okText: '删除', cancelText: '取消', onConfirm: () => remove(p) },
          { default: () => h('a-button', { type: 'link', size: 'small', danger: true }, () => '删除') },
        ),
      ])
    },
  },
]

const pagination = computed(() => ({
  current: page.value,
  pageSize: perPage,
  total: total.value,
  showSizeChanger: false,
  onChange: (p: number) => {
    page.value = p
    load()
  },
}))

onMounted(load)
</script>

<template>
  <div>
    <div class="flex items-end justify-between gap-4 mb-4">
      <div>
        <h1 class="text-[22px] font-semibold tracking-tight">文章</h1>
        <p class="text-sm text-ink-2 mt-0.5">共 {{ total }} 篇</p>
      </div>
      <RouterLink to="/admin/posts/new">
        <a-button type="primary">写一篇</a-button>
      </RouterLink>
    </div>

    <div class="flex items-center gap-2 mb-4 flex-wrap">
      <a-radio-group :value="status" button-style="solid" @update:value="switchStatus">
        <a-radio-button v-for="f in filters" :key="String(f.key)" :value="f.key">
          {{ f.label }}
        </a-radio-button>
      </a-radio-group>
      <a-button class="ml-auto" @click="load">刷新</a-button>
    </div>

    <a-table
      :columns="columns"
      :data-source="items"
      :loading="loading"
      :pagination="pagination"
      row-key="id"
      size="middle"
      :scroll="{ x: 720 }"
    />
  </div>
</template>
