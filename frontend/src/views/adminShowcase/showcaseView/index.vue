<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import type { TableColumnsType } from 'ant-design-vue'
import { showcaseApi, type InterestItem, type ProjectItem, type SkillItem } from '@/api/showcase'
import { toProblem } from '@/utils/request'
import SkeletonBlock from '@/components/base/skeletonBlock.vue'

type Tab = 'skills' | 'projects' | 'interests'
const tab = ref<Tab>('skills')
const loading = ref(true)
const errTitle = ref('')

const skills = ref<SkillItem[]>([])
const projects = ref<ProjectItem[]>([])
const interests = ref<InterestItem[]>([])

const levelText = ['', '了解', '用过', '熟练', '主力', '精通']

async function load() {
  loading.value = true
  errTitle.value = ''
  try {
    const [s, p, i] = await Promise.all([
      showcaseApi.skills(),
      showcaseApi.projects(false),
      showcaseApi.interests(),
    ])
    skills.value = s.items
    projects.value = p.items
    interests.value = i.items
  } catch (e) {
    errTitle.value = toProblem(e).title
    message.error(errTitle.value)
  } finally {
    loading.value = false
  }
}

function onTabChange(key: string | number) {
  tab.value = key as Tab
}

const skillColumns: TableColumnsType = [
  { title: '名称', dataIndex: 'name', key: 'name' },
  { title: '分类', dataIndex: 'category', key: 'category' },
  {
    title: '熟练度',
    key: 'level',
    width: 110,
    customRender: ({ record }) => {
      const s = record as SkillItem
      return `${s.level} · ${levelText[s.level] ?? '—'}`
    },
  },
  {
    title: '用它做过什么',
    dataIndex: 'description',
    key: 'description',
    ellipsis: true,
    customRender: ({ text }) => text || '（没写，这条等于作废）',
  },
]

const projectColumns: TableColumnsType = [
  { title: '名称', dataIndex: 'name', key: 'name' },
  { title: '角色', dataIndex: 'role', key: 'role', customRender: ({ text }) => text || '—' },
  { title: '技术栈', dataIndex: 'techStack', key: 'techStack', ellipsis: true, customRender: ({ text }) => text || '—' },
  {
    title: '精选',
    key: 'isFeatured',
    width: 80,
    customRender: ({ record }) => ((record as ProjectItem).isFeatured ? '是' : '—'),
  },
]

const interestColumns: TableColumnsType = [
  { title: '标题', dataIndex: 'title', key: 'title' },
  { title: '分类', dataIndex: 'category', key: 'category' },
  { title: '副标题', dataIndex: 'subtitle', key: 'subtitle', customRender: ({ text }) => text || '—' },
  {
    title: '一句为什么',
    dataIndex: 'note',
    key: 'note',
    ellipsis: true,
    customRender: ({ text }) => text || '（空着就没有信息量）',
  },
]

const columns = computed<TableColumnsType>(() => {
  if (tab.value === 'skills') return skillColumns
  if (tab.value === 'projects') return projectColumns
  return interestColumns
})

const rows = computed(() => {
  if (tab.value === 'skills') return skills.value
  if (tab.value === 'projects') return projects.value
  return interests.value
})

const emptyText = computed(() => {
  if (tab.value === 'skills') return '还没有技术栈数据，先执行 seed.sql 或手动录入'
  if (tab.value === 'projects') return '还没有作品'
  return '还没有爱好条目'
})

onMounted(load)
</script>

<template>
  <div>
    <div class="mb-4">
      <h1 class="text-[22px] font-semibold tracking-tight">展示内容</h1>
      <p class="text-sm text-ink-2 mt-0.5">技术栈 / 作品 / 爱好，首页直接读这些数据</p>
    </div>

    <a-tabs :active-key="tab" class="mb-4" @update:active-key="onTabChange">
      <a-tab-pane key="skills" tab="技术栈" />
      <a-tab-pane key="projects" tab="作品" />
      <a-tab-pane key="interests" tab="爱好" />
    </a-tabs>

    <SkeletonBlock v-if="loading" variant="text" :count="5" />

    <a-alert
      v-else-if="errTitle"
      type="error"
      show-icon
      message="加载失败"
      :description="errTitle"
      class="mb-4"
    />

    <template v-else>
      <a-table
        :columns="columns"
        :data-source="rows"
        :pagination="false"
        row-key="id"
        size="middle"
        :scroll="{ x: 640 }"
      >
        <template #emptyText>
          <a-empty :description="emptyText" />
        </template>
      </a-table>

      <a-alert
        class="mt-4"
        type="info"
        show-icon
        message="录入表单待补"
        description="接口（/skills /projects /interests）已就绪，现在可以先直接写库。"
      />
    </template>
  </div>
</template>
