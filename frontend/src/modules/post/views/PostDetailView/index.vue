<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { postApi } from '@/api/post'
import { commentApi, type CommentItem } from '@/api/comment'
import { useUserStore } from '@/stores/user'
import type { PostDetail } from '@/types/api'
import { toProblem } from '@/utils/request'
import SkeletonBlock from '@/components/base/SkeletonBlock.vue'

const props = defineProps<{ slug: string }>()
const router = useRouter()
const userStore = useUserStore()

const post = ref<PostDetail | null>(null)
const loading = ref(true)
const errTitle = ref('')
const progress = ref(0)
const scroller = ref<HTMLElement | null>(null)

const comments = ref<CommentItem[]>([])
const commentsLoading = ref(false)
const commentText = ref('')
const replyTo = ref<CommentItem | null>(null)
const submitting = ref(false)

/**
 * 全屏层的三个必须：
 * 1. body 锁滚动 —— 否则背景跟着滚
 * 2. #app 加 inert —— 焦点与屏幕阅读器不要跑到背后的列表
 * 3. 关闭后回原位 —— 见 close()
 */
function lockBackground() {
  document.body.style.overflow = 'hidden'
  document.getElementById('app')?.setAttribute('inert', '')
}

function unlockBackground() {
  document.body.style.overflow = ''
  document.getElementById('app')?.removeAttribute('inert')
}

function onScroll() {
  const el = scroller.value
  if (!el) return
  const max = el.scrollHeight - el.clientHeight
  progress.value = max > 0 ? Math.min(100, (el.scrollTop / max) * 100) : 0
}

function close() {
  // 站内点进来的才有 back；直接访问 URL 时退回列表，否则会退出站点
  if (window.history.state?.back) router.back()
  else router.replace('/posts')
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    e.preventDefault()
    close()
  }
}

async function load() {
  loading.value = true
  errTitle.value = ''
  try {
    post.value = await postApi.detail(props.slug)
  } catch (e) {
    errTitle.value = toProblem(e).title
  } finally {
    loading.value = false
  }
}

async function loadComments() {
  if (!post.value) return
  commentsLoading.value = true
  try {
    const res = await commentApi.list(post.value.id)
    comments.value = res.items ?? []
  } catch {
    // 评论挂了不影响正文阅读
  } finally {
    commentsLoading.value = false
  }
}

function startReply(c: CommentItem) {
  replyTo.value = c
  commentText.value = `回复 @${c.author.nickname}：`
}

async function submitComment() {
  if (!post.value || submitting.value) return
  if (!userStore.loggedIn) {
    message.info('登录后才能评论')
    return
  }
  if (!commentText.value.trim()) {
    message.warning('写点什么再发')
    return
  }

  submitting.value = true
  try {
    const res = await commentApi.create({
      postId: post.value.id,
      content: commentText.value.trim(),
      parentId: replyTo.value?.id,
    })
    commentText.value = ''
    replyTo.value = null
    await loadComments()
    if (res.status === 1) message.success('已发布')
    else message.info('已提交，等待审核后展示')
  } catch (e) {
    const p = toProblem(e)
    message.error(p.detail || p.title)
  } finally {
    submitting.value = false
  }
}

const publishedText = computed(() => {
  const t = post.value?.publishedAt
  if (!t) return ''
  const d = new Date(t)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
})

onMounted(async () => {
  lockBackground()
  window.addEventListener('keydown', onKeydown)
  await load()
  await loadComments()
  await nextTick()
  onScroll()
  scroller.value?.focus()
})

onBeforeUnmount(() => {
  unlockBackground()
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <Teleport to="body">
    <div
      ref="scroller"
      class="fixed inset-0 z-[60] overflow-y-auto overscroll-contain bg-bg"
      role="dialog"
      aria-modal="true"
      aria-labelledby="post-title"
      tabindex="-1"
      @scroll.passive="onScroll"
    >
      <div class="sticky top-0 z-[2] h-14 px-4 flex items-center gap-3 bg-bg border-b border-line">
        <a-button type="text" aria-label="返回" @click="close">←</a-button>
        <span class="flex-1 min-w-0 truncate text-sm text-ink-2">
          {{ post?.title || '加载中…' }}
        </span>
        <a-button type="text" aria-label="关闭" @click="close">✕</a-button>
      </div>

      <div class="sticky top-14 z-[2] h-0.5 bg-transparent">
        <span class="block h-full bg-primary transition-[width] duration-100" :style="{ width: `${progress}%` }" />
      </div>

      <div class="max-w-[720px] mx-auto px-6 pt-8 pb-24">
        <article v-if="post">
          <h1 id="post-title" class="font-serif text-[34px] leading-tight tracking-tight mb-3.5">
            {{ post.title }}
          </h1>
          <div class="flex flex-wrap gap-3 text-[13px] text-ink-2 mb-7">
            <span>{{ publishedText }}</span>
            <span aria-hidden="true">·</span>
            <span>{{ post.readingTime || 1 }} 分钟</span>
            <template v-if="post.category">
              <span aria-hidden="true">·</span>
              <span>{{ post.category }}</span>
            </template>
          </div>

          <!-- 正文由站长本人在后台撰写；若将来开放投稿，必须先过 DOMPurify -->
          <!-- eslint-disable-next-line vue/no-v-html -->
          <div class="article-body" v-html="post.contentHtml" />

          <div class="flex flex-wrap gap-1.5 mt-8">
            <a-tag v-for="t in post.tags" :key="t" class="m-0">{{ t }}</a-tag>
          </div>

          <section class="mt-11 pt-6 border-t border-line">
            <h2 class="text-[17px] font-semibold mb-4 flex items-baseline gap-2">
              评论
              <span class="text-[13px] font-normal text-ink-2">
                {{ comments.length ? comments.length + ' 条' : '还没有' }}
              </span>
            </h2>

            <div v-if="!userStore.loggedIn" class="flex items-center gap-3 p-3.5 border border-dashed border-line rounded-lg">
              <RouterLink to="/login">
                <a-button type="primary" size="small">登录后评论</a-button>
              </RouterLink>
              <span class="text-[13px] text-ink-2">不支持匿名评论</span>
            </div>

            <div v-else class="flex flex-col gap-2.5">
              <div v-if="replyTo" class="flex items-center gap-2 text-[13px] text-ink-2">
                回复 @{{ replyTo.author.nickname }}
                <a-button type="link" size="small" @click="replyTo = null">取消</a-button>
              </div>
              <a-textarea
                id="comment-box"
                v-model:value="commentText"
                :rows="3"
                placeholder="说点什么…（先审后发，站长本人除外）"
              />
              <div class="flex justify-end">
                <a-button type="primary" :loading="submitting" @click="submitComment">
                  发表评论
                </a-button>
              </div>
            </div>

            <SkeletonBlock v-if="commentsLoading" variant="text" :count="2" />

            <ul v-else-if="comments.length" class="mt-6 flex flex-col gap-5 list-none p-0">
              <li v-for="c in comments" :key="c.id">
                <div class="flex items-center gap-2 mb-1">
                  <span class="text-sm font-medium">{{ c.author.nickname }}</span>
                  <span class="text-[12px] text-ink-2">{{ c.createdAt.slice(0, 10) }}</span>
                  <a-tag v-if="c.status === 0" color="orange" class="m-0">审核中</a-tag>
                </div>
                <p class="text-[14.5px] leading-relaxed whitespace-pre-wrap break-words">{{ c.content }}</p>
                <a-button type="link" size="small" class="px-0" @click="startReply(c)">回复</a-button>

                <ul v-if="c.replies?.length" class="mt-3 pl-3.5 border-l-2 border-line flex flex-col gap-3.5 list-none">
                  <li v-for="r in c.replies" :key="r.id">
                    <div class="flex items-center gap-2 mb-1">
                      <span class="text-sm font-medium">{{ r.author.nickname }}</span>
                      <span v-if="r.replyToName" class="text-[12px] text-ink-2">
                        回复 @{{ r.replyToName }}
                      </span>
                      <a-tag v-if="r.status === 0" color="orange" class="m-0 ml-auto">审核中</a-tag>
                    </div>
                    <p class="text-[14.5px] leading-relaxed whitespace-pre-wrap break-words">{{ r.content }}</p>
                    <a-button type="link" size="small" class="px-0" @click="startReply(r)">回复</a-button>
                  </li>
                </ul>
              </li>
            </ul>

            <p v-else class="text-[13px] text-ink-2 mt-4">还没有评论，来说第一句。</p>
          </section>

          <nav class="flex justify-between gap-3 mt-10 pt-6 border-t border-line">
            <RouterLink v-if="post.prevSlug" :to="`/posts/${post.prevSlug}`">
              <a-button>← 上一篇</a-button>
            </RouterLink>
            <span v-else />
            <RouterLink v-if="post.nextSlug" :to="`/posts/${post.nextSlug}`">
              <a-button>下一篇 →</a-button>
            </RouterLink>
          </nav>
        </article>

        <SkeletonBlock v-else-if="loading" variant="text" :count="8" />

        <a-result v-else status="404" title="404" :sub-title="errTitle">
          <template #extra>
            <a-button type="primary" @click="close">回到列表</a-button>
          </template>
        </a-result>
      </div>
    </div>
  </Teleport>
</template>
