<script setup lang="ts">
import {
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from 'vue'

import { Browser } from '@wailsio/runtime'
import { svgStyles, texToSVG } from '../lib/mathjax'

type HeadingItem = {
  id: string
  text: string
  level: number
}

const props = defineProps({
  html: {
    type: String,
    default: '',
  },

  css: {
    type: String,
    default: '',
  },
})

const emit = defineEmits<{
  'toc-change': [headings: HeadingItem[]]
  'layout-change': []
}>()

const hostRef = ref<HTMLElement | null>(null)

let shadowRoot: ShadowRoot | null = null
let renderGeneration = 0

// 保留实际 heading 节点，滚动时直接计算位置，避免重复 querySelectorAll。
let headingElements: HTMLElement[] = []

const handleNoteLink = (event: Event) => {
  if (!(event instanceof MouseEvent)) {
    return
  }

  if (event.type === 'auxclick' && event.button !== 1) {
    return
  }

  if (event.type === 'click' && event.button !== 0) {
    return
  }

  const target = event.target
  if (!(target instanceof Element)) {
    return
  }

  const anchor = target.closest('a')
  if (!anchor || !shadowRoot?.contains(anchor)) {
    return
  }

  const href = anchor.getAttribute('href')?.trim() ?? ''
  event.preventDefault()
  event.stopPropagation()

  if (!href) {
    console.warn('Blocked empty note link')
    return
  }

  if (href.startsWith('#')) {
    let id = href.slice(1)
    try {
      id = decodeURIComponent(id)
    } catch {
      console.warn('Blocked invalid note anchor:', href)
      return
    }

    const heading = shadowRoot.getElementById(id)
    if (!heading) {
      console.warn('Note anchor target not found:', href)
      return
    }

    heading.scrollIntoView({
      behavior: 'smooth',
      block: 'start',
    })
    return
  }

  const schemeMatch = href.match(/^([a-z][a-z\d+.-]*):/i)
  const scheme = schemeMatch?.[1].toLowerCase()
  if (scheme !== 'http' && scheme !== 'https' && scheme !== 'mailto') {
    console.warn('Blocked unsupported note link:', href)
    return
  }

  void Browser.OpenURL(href).catch((error) => {
    console.error('Failed to open external note link:', error)
  })
}

const extractHeadings = () => {
  if (!shadowRoot) {
    headingElements = []
    emit('toc-change', [])
    return
  }

  headingElements = Array.from(
      shadowRoot.querySelectorAll<HTMLElement>(
          'h1, h2, h3, h4, h5, h6',
      ),
  )

  const headings = headingElements.map(
      (heading, index) => {
        if (!heading.id) {
          heading.id = `qoda-heading-${index}`
        }

        return {
          id: heading.id,
          text: heading.textContent?.trim() || '',
          level: Number(
              heading.tagName.substring(1),
          ),
        }
      },
  )

  emit('toc-change', headings)
}

type Formula = { tex: string; display: boolean; target: HTMLElement }

function collectFormulas(content: HTMLElement): Formula[] {
  const formulas: Formula[] = []
  const ignored = 'pre, code, .nostem, .nolatexmath, mjx-container, svg, math, script, style, textarea'
  for (const block of Array.from(content.querySelectorAll<HTMLElement>('.stemblock > .content'))) {
    if (block.closest(ignored)) continue
    const text = block.textContent.trim()
    if (text.startsWith('\\[') && text.endsWith('\\]')) {
      formulas.push({ tex: text.slice(2, -2), display: true, target: block })
    }
  }

  // 先收集文本节点，再拆分，避免改变 TreeWalker 当前遍历的树。
  const walker = document.createTreeWalker(content, NodeFilter.SHOW_TEXT)
  const texts: Text[] = []
  for (let node = walker.nextNode() as Text | null; node; node = walker.nextNode() as Text | null) {
    if (node.data.includes('\\(') && !node.parentElement?.closest(ignored + ', .stemblock')) {
      texts.push(node)
    }
  }
  for (const node of texts) {
    const fragment = document.createDocumentFragment()
    let offset = 0
    for (const match of node.data.matchAll(/\\\(([\s\S]*?)\\\)/g)) {
      const target = document.createElement('span')
      target.textContent = match[0]
      fragment.append(node.data.slice(offset, match.index), target)
      formulas.push({ tex: match[1], display: false, target })
      offset = match.index + match[0].length
    }
    if (offset) {
      fragment.append(node.data.slice(offset))
      node.replaceWith(fragment)
    }
  }
  return formulas.sort((a, b) =>
    a.target.compareDocumentPosition(b.target) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1,
  )
}

async function renderMath(content: HTMLElement, root: ShadowRoot, generation: number) {
  const current = () => generation === renderGeneration && content.isConnected &&
    content.getRootNode() === root
  try {
    const formulas = collectFormulas(content)
    if (!formulas.length || !current()) return
    const style = document.createElement('style')
    const css = await svgStyles()
    if (!current()) return
    style.textContent = css
    root.prepend(style)

    for (const { tex, display, target } of formulas) {
      if (!current()) return
      try {
        const result = await texToSVG(tex, display)
        if (!current()) return
        if (!target.isConnected || !content.contains(target)) continue
        if (display) target.replaceChildren(result)
        else target.replaceWith(result)
      } catch (error) {
        if (!current()) return
        console.error('Failed to convert note formula:', error)
      }
    }
    // 转换时加载的扩展可能给输出样式表添加规则。
    if (!current()) return
    const finalCss = await svgStyles()
    if (current() && finalCss !== css) style.textContent = finalCss
  } catch (error) {
    if (current()) console.error('Failed to render note math:', error)
  } finally {
    if (current()) emit('layout-change')
  }
}

const renderNote = () => {
  if (!shadowRoot) return
  const generation = ++renderGeneration

  const style = document.createElement('style')
  style.textContent = props.css

  const content = document.createElement('div')
  content.className = 'note-root'
  content.innerHTML = props.html

  shadowRoot.replaceChildren(
      style,
      content,
  )

  /*
   * TOC 只依赖 Asciidoctor HTML。必须在 MathJax 之前同步生成，
   * 公式加载、排队或失败都不能阻断 heading 提取。
   */
  extractHeadings()

  void renderMath(content, shadowRoot, generation)
}

const scrollToHeading = (id: string) => {
  if (!shadowRoot) {
    return
  }

  const heading = shadowRoot.getElementById(id)

  heading?.scrollIntoView({
    behavior: 'smooth',
    block: 'start',
  })
}

/*
 * 当前章节以 Reader 顶部向下 threshold 像素的位置为激活线。
 *
 * 最后一个越过激活线的 heading，就是当前正在阅读的章节。
 * 如果页面还没有滚到第一个 heading，则保持第一项 active。
 */
const getActiveHeading = (
    readerTop: number,
    threshold = 100,
) => {
  if (headingElements.length === 0) {
    return null
  }

  const activeLine = readerTop + threshold

  let activeHeading = headingElements[0]

  for (const heading of headingElements) {
    const top =
        heading.getBoundingClientRect().top

    if (top <= activeLine) {
      activeHeading = heading
      continue
    }

    break
  }

  return activeHeading.id
}

onMounted(() => {
  if (!hostRef.value) {
    return
  }

  shadowRoot = hostRef.value.attachShadow({
    mode: 'open',
  })

  shadowRoot.addEventListener('click', handleNoteLink)
  shadowRoot.addEventListener('auxclick', handleNoteLink)

  renderNote()
})

watch(
    () => [
      props.html,
      props.css,
    ],
    () => {
      renderNote()
    },
)

onBeforeUnmount(() => {
  renderGeneration++
  headingElements = []

  shadowRoot?.removeEventListener('click', handleNoteLink)
  shadowRoot?.removeEventListener('auxclick', handleNoteLink)
  shadowRoot = null
})

defineExpose({
  scrollToHeading,
  getActiveHeading,
})
</script>

<template>
  <div
      ref="hostRef"
      class="block w-full"
  />
</template>
