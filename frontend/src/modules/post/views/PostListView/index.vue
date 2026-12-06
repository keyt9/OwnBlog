<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterView } from 'vue-router'
import { postApi } from '@/api/post'
import type { ListQuery, PostListItem } from '@/types/api'
import { toProblem } from '@/utils/request'
import PostCard from '@/modules/post/components/PostCard/index.vue'
import SkeletonBlock from '@/components/base/SkeletonBlock.vue'

const items = ref<PostListItem[]>([])
const loading = ref(true)
const errorTitle = ref('')
const page = ref(1)
const perPage = ref(9)
const total = ref(0)
const keyword = ref('')

const query: ListQuery = { sort: [{ field: 'publishedAt', order: 'desc' }] }

async function load() {
  loading.value = true
  errorTitle.value = ''
  try {
    const res = await postApi.list({
      ...query,
      page: page.value,
      perPage: perPage.value,
      q: keyword.value || undefined,
      withTotal: true,
    })
    items.value = res.items ?? []
    total.value = res.pagination.total ?? 0
  } catch (e) {
    errorTitle.value = toProblem(e).title
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  load()
}

function onPage(p: number) {
  page.value = p
  load()
}

onMounted(load)
</script>

<template>
  <div class="max-w-[1120px] mx-auto px-6 py-16">
    <div class="flex items-baseline justify-between gap-4 mb-6">
      <div>
        <h1 class="text-[26px] font-semibold tracking-tight">文章</h1>
        <p class="text-sm text-ink-2 mt-1">纵向列表，适合扫读与查找</p>
      </div>
    </div>

    <a-input-search
      v-model:value="keyword"
      placeholder="搜标题…"
      size="large"
      class="max-w-md mb-6"
      allow-clear
      @search="search"
    />

    <SkeletonBlock v-if="loading" variant="card" :count="3" />

    <a-result
      v-else-if="errorTitle"
      status="warning"
      title="加载失败"
      :sub-title="errorTitle"
    >
      <template #extra>
        <a-button @click="load">重试</a-button>
      </template>
    </a-result>

    <a-empty v-else-if="items.length === 0" description="没有匹配的文章，换个词试试" />

    <template v-else>
      <div class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        <PostCard
          v-for="(p, i) in items"
          :key="p.id"
          :post="p"
          :priority="i === 0 ? 'high' : undefined"
        />
      </div>

      <div class="flex justify-center mt-8">
        <a-pagination
          :current="page"
          :page-size="perPage"
          :total="total"
          :show-size-changer="false"
          @change="onPage"
        />
      </div>
    </template>

    <!-- 详情渲染在这一层：列表不卸载，关掉就能回到原位置 -->
    <RouterView />
  </div>
</template>
