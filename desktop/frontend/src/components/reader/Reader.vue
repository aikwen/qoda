<script setup lang="ts">
import { onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { render } from '../../api/render'
import { readStyle } from '../../api/style'
import { renderFormulas } from '../../lib/formula'
import { LoaderCircle } from 'lucide-vue-next'
import * as shortcut from '../../lib/shortcut'
import { Browser } from '@wailsio/runtime'

interface Heading {
  title: string
  level: number
  element: HTMLHeadingElement
}

const props = defineProps<{
  path: string
  refreshVersion: number
}>()

const rendering = defineModel<boolean>('rendering', {
  required: true,
})

const frame = ref<HTMLIFrameElement | null>(null)
const outline = ref<HTMLElement | null>(null)

const html = ref('')
const frameVersion = ref(0)
const headings = shallowRef<Heading[]>([])
const activeIndex = ref(-1)
const errorMessage = ref('')

let requestId = 0
let frameDocument: Document | null = null
let frameWindow: Window | null = null
let animationFrame = 0
let selectedScrollTop: number | null = null

// 正文滚动条样式，与用户的文档样式独立。
const scrollbarStyle = `
  html {
    scrollbar-width: auto;
    scrollbar-color: auto;
  }

  html::-webkit-scrollbar {
    width: 4px;
    height: 4px;
  }

  html::-webkit-scrollbar-track {
    background: transparent;
  }

  html::-webkit-scrollbar-thumb {
    background: transparent;
    border-radius: 999px;
  }

  html:hover::-webkit-scrollbar-thumb {
    background: #d4d4d8;
  }

  html::-webkit-scrollbar-thumb:hover {
    background: #a1a1aa;
  }
`

// 加载文档及样式，仅应用最近一次渲染请求的结果。
async function loadDocument(force = false) {
  const id = ++requestId

  rendering.value = true
  errorMessage.value = ''

  try {
    const [content, css] = await Promise.all([
      render(props.path, force),
      readStyle(),
    ])

    if (id !== requestId) return

    unbindFrameEvents()

    headings.value = []
    activeIndex.value = -1

    html.value = `
      <!DOCTYPE html>
      <html lang="zh-CN">
        <head>
          <meta charset="UTF-8">
          <style>${css}</style>
          <style>${scrollbarStyle}</style>
        </head>
        <body>${content}</body>
      </html>
    `

    frameVersion.value = id
  } catch (error) {
    if (id !== requestId) return

    unbindFrameEvents()

    headings.value = []
    activeIndex.value = -1
    errorMessage.value = String(error)

    rendering.value = false
  }
}

// 文档加载完成后初始化目录，并结束渲染状态。
function handleFrameLoad(event: Event) {
  const iframe = event.currentTarget as HTMLIFrameElement | null

  if (!iframe || iframe !== frame.value) return

  const id = Number(iframe.dataset.requestId)

  if (id !== requestId) return

  try {
    loadOutline()
  } finally {
    if (id === requestId) {
      rendering.value = false
    }
  }
}

// 提取正文目录，绑定文档事件并异步渲染公式。
function loadOutline() {
  unbindFrameEvents()

  const doc = frame.value?.contentDocument
  const win = frame.value?.contentWindow

  if (!doc || !win) {
    headings.value = []
    activeIndex.value = -1
    return
  }

  headings.value = Array.from(
      doc.querySelectorAll<HTMLHeadingElement>(
          'h2, h3, h4, h5, h6'
      )
  ).map(element => ({
    title: element.textContent?.trim() ?? '',
    level: Number(element.tagName.slice(1)),
    element,
  }))

  frameDocument = doc
  frameWindow = win

  shortcut.attach(doc)

  doc.addEventListener('scroll', handleScroll, {
    passive: true,
  })

  doc.addEventListener('click', handleDocumentLink)
  doc.addEventListener('auxclick', handleDocumentLink)

  win.addEventListener('resize', handleScroll)

  updateActiveHeading()

  // 判断当前文档是否仍然有效。
  const isCurrent = () =>
      frameDocument === doc &&
      frame.value?.contentDocument === doc

  // 公式异步渲染，不阻塞正文显示和目录初始化。
  void renderFormulas(doc, isCurrent).finally(() => {
    if (isCurrent()) {
      updateActiveHeading()
    }
  })
}

// 将高频滚动事件合并到下一帧处理。
function handleScroll() {
  if (animationFrame) return

  animationFrame = requestAnimationFrame(() => {
    animationFrame = 0
    updateActiveHeading()
  })
}

// 最后一个越过激活线的标题为当前章节。
function updateActiveHeading() {
  if (!headings.value.length) {
    activeIndex.value = -1
    return
  }

  const scrollingElement = frameDocument?.scrollingElement

  if (scrollingElement) {
    const {
      scrollTop,
      scrollHeight,
      clientHeight,
    } = scrollingElement

    // 正文位置未发生变化时，保留用户主动选择的章节。
    if (selectedScrollTop !== null) {
      if (Math.abs(scrollTop - selectedScrollTop) < 0.5) {
        return
      }

      selectedScrollTop = null
    }

    // 滚动到底部时激活最后一个章节。
    if (
        scrollHeight > clientHeight &&
        scrollTop + clientHeight >= scrollHeight - 2
    ) {
      activeIndex.value = headings.value.length - 1
      return
    }
  }

  const threshold = 100
  let index = 0

  for (let i = 0; i < headings.value.length; i++) {
    const top =
        headings.value[i]!.element.getBoundingClientRect().top

    if (top > threshold) break

    index = i
  }

  activeIndex.value = index
}

// 高亮指定章节，并将正文滚动至对应位置。
function scrollToHeading(index: number) {
  const heading = headings.value[index]

  if (!heading) return

  activeIndex.value = index

  heading.element.scrollIntoView({
    behavior: 'instant',
    block: 'start',
  })

  // 记录实际滚动位置，避免自动高亮覆盖当前选择。
  selectedScrollTop =
      frameDocument?.scrollingElement?.scrollTop ?? null
}

// 保证当前章节在左侧目录的可视范围内。
function scrollToActiveOutline() {
  const container = outline.value

  if (!container || activeIndex.value < 0) return

  const element = container.querySelector<HTMLElement>(
      `[data-index="${activeIndex.value}"]`
  )

  if (!element) return

  element.scrollIntoView({
    behavior: 'auto',
    block: 'nearest',
  })
}

// 释放旧文档绑定的事件。
function unbindFrameEvents() {
  if (frameDocument) {
    shortcut.detach(frameDocument)
  }

  frameDocument?.removeEventListener('scroll', handleScroll)
  frameDocument?.removeEventListener('click', handleDocumentLink)
  frameDocument?.removeEventListener('auxclick', handleDocumentLink)
  frameWindow?.removeEventListener('resize', handleScroll)

  frameDocument = null
  frameWindow = null
  selectedScrollTop = null

  if (animationFrame) {
    cancelAnimationFrame(animationFrame)
    animationFrame = 0
  }
}

// 拦截正文链接，外部链接交给系统默认浏览器。
function handleDocumentLink(event: MouseEvent) {
  if (event.type === 'click' && event.button !== 0) return
  if (event.type === 'auxclick' && event.button !== 1) return

  const target = event.target as Node | null

  const element = target?.nodeType === Node.ELEMENT_NODE
      ? target as Element
      : target?.parentElement

  const anchor = element?.closest('a[href]')

  if (!anchor) return

  event.preventDefault()
  event.stopPropagation()

  const href = anchor.getAttribute('href')?.trim() ?? ''

  if (!href) return

  // 处理当前文档内的锚点。
  if (href.startsWith('#')) {
    try {
      const id = decodeURIComponent(href.slice(1))

      if (!id) {
        frameWindow?.scrollTo({
          top: 0,
          behavior: 'smooth',
        })
        return
      }

      frameDocument?.getElementById(id)?.scrollIntoView({
        behavior: 'smooth',
        block: 'start',
      })
    } catch (error) {
      console.warn('Invalid document anchor:', error)
    }

    return
  }

  // 仅允许受支持的外部链接协议。
  let url: URL

  try {
    url = new URL(href)
  } catch {
    console.warn('Unsupported document link:', href)
    return
  }

  if (!['http:', 'https:', 'mailto:'].includes(url.protocol)) {
    console.warn('Unsupported link protocol:', url.protocol)
    return
  }

  void Browser.OpenURL(url.href).catch(error => {
    console.error('Failed to open external link:', error)
  })
}

watch(
    () => props.path,
    () => loadDocument(),
    { immediate: true }
)

watch(
    () => props.refreshVersion,
    () => loadDocument(true)
)

watch(
    activeIndex,
    scrollToActiveOutline,
    { flush: 'post' }
)

onBeforeUnmount(() => {
  requestId++
  unbindFrameEvents()
})
</script>

<template>
  <main class="relative flex min-h-0 flex-1 overflow-hidden rounded-lg bg-white pt-7">
    <!-- Outline -->
    <aside
        ref="outline"
        class="select-none outline-scroll w-52 shrink-0 overflow-x-hidden overflow-y-auto px-3 pb-4"
    >
      <div class="mb-3 px-2 text-xs font-medium text-zinc-400">
        CONTENTS
      </div>

      <nav class="flex flex-col gap-0.5">
        <button
            v-for="(heading, index) in headings"
            :key="index"
            :data-index="index"
            :title="heading.title"
            :style="{
              paddingLeft: `${8 + (heading.level - 2) * 12}px`
            }"
            class="block w-full cursor-pointer truncate rounded-md py-1.5 pr-2 text-left text-xs transition-colors"
            :class="activeIndex === index
              ? 'bg-zinc-100 font-medium text-zinc-900'
              : 'text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900'"
            @click="scrollToHeading(index)"
        >
          {{ heading.title }}
        </button>
      </nav>
    </aside>

    <!-- Document -->
    <div
        v-if="errorMessage"
        class="min-w-0 flex-1 overflow-auto p-6 text-sm text-red-500"
    >
      {{ errorMessage }}
    </div>

    <iframe
        v-else-if="html"
        :key="frameVersion"
        ref="frame"
        title="Note"
        :srcdoc="html"
        :data-request-id="frameVersion"
        sandbox="allow-same-origin"
        class="min-w-0 flex-1 border-0 bg-white"
        @load="handleFrameLoad"
    />

    <!-- Loading -->
    <div
        v-if="rendering"
        role="status"
        class="absolute inset-0 z-20 flex select-none flex-col items-center justify-center gap-3 bg-white"
    >
      <LoaderCircle
          :size="26"
          class="animate-spin text-zinc-400"
      />

      <span class="text-sm text-zinc-400">
    Loading document...
  </span>
    </div>
  </main>
</template>

<style scoped>
.outline-scroll::-webkit-scrollbar {
  width: 4px;
}

.outline-scroll::-webkit-scrollbar-track {
  background: transparent;
}

.outline-scroll::-webkit-scrollbar-thumb {
  background: transparent;
  border-radius: 999px;
}

.outline-scroll:hover::-webkit-scrollbar-thumb {
  background: #d4d4d8;
}

.outline-scroll::-webkit-scrollbar-thumb:hover {
  background: #a1a1aa;
}
</style>