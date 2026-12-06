<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { message, Modal } from 'ant-design-vue'
import MarkdownIt from 'markdown-it'
import { adminPostApi, type PostPayload } from '@/api/admin'
import { postApi } from '@/api/post'
import { toProblem } from '@/utils/request'

const route = useRoute()
const router = useRouter()

const md = new MarkdownIt({ html: false, linkify: true, breaks: true })

const id = computed(() => {
  const raw = route.params.id
  const v = Array.isArray(raw) ? raw[0] : raw
  return v ? Number(v) : null
})
const isEdit = computed(() => Boolean(id.value))
const isNew = computed(() => route.name === 'admin-post-new')

const form = ref<PostPayload>({
  title: '',
  slug: '',
  summary: '',
  coverUrl: '',
  contentMd: '',
  categoryId: null,
  tagIds: [],
  status: 0,
  visibility: 0,
  allowComment: true,
})

const categories = ref<{ id: number; name: string; slug: string }[]>([])
const tags = ref<{ id: number; name: string; slug: string }[]>([])

// a-select 清空会给 undefined，用计算属性转回 null，避免把 undefined 发给后端
const categoryModel = computed({
  get: () => form.value.categoryId ?? undefined,
  set: (v: number | undefined) => {
    form.value.categoryId = (v ?? null) as number | null
    touch()
  },
})
const categoryOptions = computed(() => categories.value.map((c) => ({ label: c.name, value: c.id })))

const loading = ref(false)
const saving = ref(false)
const errTitle = ref('')
const msg = ref('')
const dirty = ref(false)

const previewHtml = computed(() => md.render(form.value.contentMd || ''))
const wordCount = computed(() => (form.value.contentMd || '').replace(/\s/g, '').length)

function touch() {
  dirty.value = true
  msg.value = ''
}

watch(
  () => form.value.contentMd,
  () => touch(),
)

async function loadRefs() {
  const [cats, tgs] = await Promise.all([postApi.categories(), postApi.tags()])
  categories.value = cats.items
  tags.value = tgs.items
}

async function loadPost() {
  if (!id.value) return
  loading.value = true
  try {
    const d = await adminPostApi.detail(id.value)
    form.value = {
      title: d.title,
      slug: d.slug,
      summary: d.summary,
      coverUrl: d.coverUrl,
      contentMd: d.contentMd,
      categoryId: d.categoryId,
      tagIds: d.tagIds,
      status: d.status,
      visibility: d.visibility,
      allowComment: d.allowComment,
    }
    dirty.value = false
  } catch (e) {
    errTitle.value = toProblem(e).title
  } finally {
    loading.value = false
  }
}

function toggleTag(tagId: number) {
  const i = form.value.tagIds.indexOf(tagId)
  if (i >= 0) form.value.tagIds.splice(i, 1)
  else form.value.tagIds.push(tagId)
  touch()
}

async function save(status: 0 | 1) {
  if (saving.value) return
  if (!form.value.title.trim()) {
    errTitle.value = '标题不能为空'
    return
  }

  saving.value = true
  errTitle.value = ''
  msg.value = ''
  try {
    if (isEdit.value && id.value) {
      await adminPostApi.update({ ...form.value, id: id.value, status })
    } else {
      const res = await adminPostApi.create({ ...form.value, status })
      dirty.value = false
      // 新建成功后改成编辑态，避免再点一次"发布"又建一篇
      await router.replace(`/admin/posts/${res.id}/edit`)
    }
    form.value.status = status
    dirty.value = false
    msg.value = status === 1 ? '已发布' : '已存为草稿'
  } catch (e) {
    const p = toProblem(e)
    errTitle.value = p.detail || p.title
  } finally {
    saving.value = false
  }
}

function viewOnSite() {
  if (!form.value.slug) {
    message.warning('先保存一次，才有可访问的链接')
    return
  }
  window.open(`/posts/${form.value.slug}`, '_blank')
}

onBeforeRouteLeave(() => {
  if (!dirty.value) return true
  return new Promise<boolean>((resolve) => {
    Modal.confirm({
      title: '有未保存的修改',
      content: '确定离开当前页面？',
      okText: '离开',
      cancelText: '留下',
      onOk: () => resolve(true),
      onCancel: () => resolve(false),
    })
  })
})

onMounted(async () => {
  await loadRefs()
  if (isEdit.value) await loadPost()
  if (isNew.value) dirty.value = false
})
</script>

<template>
  <div>
    <div class="flex items-end justify-between gap-4 mb-4">
      <div>
        <h1 class="text-[22px] font-semibold tracking-tight">{{ isEdit ? '编辑文章' : '写一篇' }}</h1>
        <p class="text-sm text-ink-2 mt-0.5">
          {{ form.contentMd ? `${wordCount} 字` : 'Markdown 编写，右侧实时预览' }}
        </p>
      </div>
      <a-button type="link" @click="router.push('/admin/posts')">返回列表</a-button>
    </div>

    <a-alert v-if="errTitle" type="error" show-icon :message="errTitle" class="mb-4" closable @close="errTitle = ''" />
    <a-alert v-if="msg" type="success" show-icon :message="msg" class="mb-4" closable @close="msg = ''" />

    <a-spin :spinning="loading">
      <a-form layout="vertical">
        <div class="grid gap-x-4 md:grid-cols-2">
          <a-form-item label="标题" class="md:col-span-2">
            <a-input v-model:value="form.title" placeholder="一句话说清这篇讲什么" @change="touch" />
          </a-form-item>

          <a-form-item label="短链（slug）" extra="只能用小写字母、数字、连字符；发布后改它会让旧链接失效">
            <a-input v-model:value="form.slug" placeholder="留空自动生成，例如 go-gc" @change="touch" />
          </a-form-item>

          <a-form-item label="摘要" extra="留空自动截取正文前 120 字">
            <a-input v-model:value="form.summary" placeholder="留空自动截取正文前 120 字" @change="touch" />
          </a-form-item>

          <a-form-item label="分类">
            <a-select
              v-model:value="categoryModel"
              :options="categoryOptions"
              placeholder="不分类"
              allow-clear
              class="w-full"
            />
          </a-form-item>

          <a-form-item label="封面图 URL" extra="可留空；有图时列表更醒目">
            <a-input v-model:value="form.coverUrl" placeholder="https://…" @change="touch" />
          </a-form-item>

          <a-form-item label="标签" class="md:col-span-2">
            <div class="flex flex-wrap gap-2">
              <a-tag
                v-for="t in tags"
                :key="t.id"
                :color="form.tagIds.includes(t.id) ? 'blue' : undefined"
                class="cursor-pointer"
                style="margin: 0"
                @click="toggleTag(t.id)"
              >
                {{ t.name }}
              </a-tag>
              <span v-if="tags.length === 0" class="text-[13px] text-ink-2">
                还没有标签，先在「分类与标签」里建
              </span>
            </div>
          </a-form-item>
        </div>

        <div class="grid gap-4 md:grid-cols-2">
          <a-form-item label="正文（Markdown）">
            <a-textarea
              v-model:value="form.contentMd"
              :rows="16"
              class="font-mono text-[13px]"
              placeholder="## 小标题&#10;&#10;正文…&#10;&#10;```go&#10;fmt.Println(&quot;hello&quot;)&#10;```"
            />
          </a-form-item>

          <a-form-item label="预览">
            <div class="article-body border border-line rounded-lg p-4 max-h-[420px] overflow-auto bg-surface">
              <a-empty
                v-if="!form.contentMd"
                :image="undefined"
                description="左边写，这里实时渲染。原始 HTML 不会被执行，这是有意的。"
              />
              <!-- eslint-disable-next-line vue/no-v-html -->
              <div v-else v-html="previewHtml" />
            </div>
          </a-form-item>
        </div>
      </a-form>

      <div class="flex items-center gap-2 flex-wrap mt-2">
        <a-button :loading="saving" @click="save(0)">存草稿</a-button>
        <a-button type="primary" :loading="saving" @click="save(1)">保存并发布</a-button>
        <a-button @click="viewOnSite">看前台效果</a-button>
        <span class="flex-1" />
        <a-tag :color="form.status === 1 ? 'green' : 'default'">
          {{ form.status === 1 ? '当前：已发布' : '当前：草稿' }}
        </a-tag>
      </div>
    </a-spin>
  </div>
</template>
