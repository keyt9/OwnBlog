<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import { postApi } from '@/api/post'
import { adminTaxonomyApi } from '@/api/taxonomy'
import { toProblem } from '@/utils/request'

interface Row {
  id: number
  name: string
  slug: string
}

const categories = ref<Row[]>([])
const tags = ref<Row[]>([])
const errTitle = ref('')
const msg = ref('')

const newCategory = ref('')
const newCategorySort = ref(0)
const newTag = ref('')
const saving = ref(false)

async function load() {
  errTitle.value = ''
  try {
    const [c, t] = await Promise.all([postApi.categories(), postApi.tags()])
    categories.value = c.items
    tags.value = t.items
  } catch (e) {
    errTitle.value = toProblem(e).title
  }
}

async function addCategory() {
  if (!newCategory.value.trim() || saving.value) return
  saving.value = true
  errTitle.value = ''
  msg.value = ''
  try {
    await adminTaxonomyApi.createCategory({
      name: newCategory.value.trim(),
      sort: newCategorySort.value,
    })
    newCategory.value = ''
    newCategorySort.value = 0
    msg.value = '分类已添加'
    await load()
  } catch (e) {
    const p = toProblem(e)
    errTitle.value = p.detail || p.title
  } finally {
    saving.value = false
  }
}

async function addTag() {
  if (!newTag.value.trim() || saving.value) return
  saving.value = true
  errTitle.value = ''
  msg.value = ''
  try {
    await adminTaxonomyApi.createTag({ name: newTag.value.trim() })
    newTag.value = ''
    msg.value = '标签已添加'
    await load()
  } catch (e) {
    const p = toProblem(e)
    errTitle.value = p.detail || p.title
  } finally {
    saving.value = false
  }
}

async function removeCategory(row: Row) {
  try {
    await adminTaxonomyApi.removeCategory(row.id)
    message.success('分类已删除')
    await load()
  } catch (e) {
    const p = toProblem(e)
    message.error(p.detail || p.title)
  }
}

async function removeTag(row: Row) {
  try {
    await adminTaxonomyApi.removeTag(row.id)
    message.success('标签已删除')
    await load()
  } catch (e) {
    const p = toProblem(e)
    message.error(p.detail || p.title)
  }
}

onMounted(load)
</script>

<template>
  <div>
    <div class="mb-4">
      <h1 class="text-[22px] font-semibold tracking-tight">分类与标签</h1>
      <p class="text-sm text-ink-2 mt-0.5">分类单层用于归档；标签用于横向聚类</p>
    </div>

    <a-alert v-if="errTitle" type="error" show-icon :message="errTitle" class="mb-4" />
    <a-alert v-if="msg" type="success" show-icon :message="msg" class="mb-4" />

    <div class="grid gap-5 lg:grid-cols-2">
      <a-card :title="`分类（${categories.length}）`">
        <div class="flex gap-2 mb-4">
          <a-input
            v-model:value="newCategory"
            placeholder="新分类名，例如「后端」"
            class="flex-1 min-w-0"
            @press-enter="addCategory"
          />
          <a-input-number v-model:value="newCategorySort" placeholder="排序" :min="0" style="width: 92px" />
          <a-button type="primary" :loading="saving" @click="addCategory">添加</a-button>
        </div>

        <div v-if="categories.length === 0" class="py-2">
          <a-empty :image="undefined" description="还没有分类" />
        </div>
        <ul v-else class="list-none p-0 m-0 flex flex-col divide-y divide-line">
          <li v-for="c in categories" :key="c.id" class="flex items-center gap-2 py-2">
            <span class="font-medium">{{ c.name }}</span>
            <span class="text-xs text-ink-2 truncate">/{{ c.slug }}</span>
            <a-popconfirm
              :title="`删除分类「${c.name}」？分类下还有文章时会被拒绝。`"
              ok-text="删除"
              cancel-text="取消"
              @confirm="removeCategory(c)"
            >
              <a-button class="ml-auto" type="link" size="small" danger>删除</a-button>
            </a-popconfirm>
          </li>
        </ul>
      </a-card>

      <a-card :title="`标签（${tags.length}）`">
        <div class="flex gap-2 mb-4">
          <a-input
            v-model:value="newTag"
            placeholder="新标签，例如「Go」"
            class="flex-1 min-w-0"
            @press-enter="addTag"
          />
          <a-button type="primary" :loading="saving" @click="addTag">添加</a-button>
        </div>

        <div v-if="tags.length === 0" class="py-2">
          <a-empty :image="undefined" description="还没有标签" />
        </div>
        <div v-else class="flex flex-wrap gap-2">
          <a-popconfirm
            v-for="t in tags"
            :key="t.id"
            :title="`删除标签「${t.name}」？文章上的这个标签会一起移除。`"
            ok-text="删除"
            cancel-text="取消"
            @confirm="removeTag(t)"
          >
            <a-tag class="cursor-pointer" style="margin: 0">{{ t.name }} ×</a-tag>
          </a-popconfirm>
        </div>

        <p class="text-xs text-ink-2 mt-4 mb-0">
          中文名会自动生成随机 slug（如 tag-a738653d），之后可改成有意义的英文——它只影响 URL。
        </p>
      </a-card>
    </div>
  </div>
</template>
