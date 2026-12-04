<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'

/**
 * 横向卡片轨道。不引轮播库：
 * scroll-snap 负责对齐，overflow 负责滚动，箭头只是调 scrollBy。
 * 插槽子项需自带 flex-basis（用 .rail-item 类）。
 */
const track = ref<HTMLElement | null>(null)
const canPrev = ref(false)
const canNext = ref(false)
let ro: ResizeObserver | null = null

function updateArrows() {
  const el = track.value
  if (!el) return
  canPrev.value = el.scrollLeft > 8
  canNext.value = el.scrollLeft + el.clientWidth < el.scrollWidth - 8
}

function scrollBy(dir: 1 | -1) {
  const el = track.value
  if (!el) return
  const step = Math.max(280, Math.floor(el.clientWidth * 0.8))
  el.scrollBy({ left: dir * step, behavior: 'smooth' })
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'ArrowRight') {
    e.preventDefault()
    scrollBy(1)
  } else if (e.key === 'ArrowLeft') {
    e.preventDefault()
    scrollBy(-1)
  }
}

onMounted(async () => {
  await nextTick()
  updateArrows()
  if (track.value && typeof ResizeObserver !== 'undefined') {
    ro = new ResizeObserver(() => updateArrows())
    ro.observe(track.value)
  }
})

onBeforeUnmount(() => ro?.disconnect())
</script>

<template>
  <div class="relative">
    <div class="hidden md:flex absolute -top-11 right-0 gap-2">
      <a-button size="small" shape="circle" :disabled="!canPrev" aria-label="向左滚动" @click="scrollBy(-1)">
        ←
      </a-button>
      <a-button size="small" shape="circle" :disabled="!canNext" aria-label="向右滚动" @click="scrollBy(1)">
        →
      </a-button>
    </div>

    <ul
      ref="track"
      class="flex gap-4 overflow-x-auto snap-x snap-mandatory overscroll-x-contain pb-2 scroll-smooth"
      role="list"
      tabindex="0"
      @scroll.passive="updateArrows"
      @keydown="onKey"
    >
      <slot />
    </ul>
  </div>
</template>
