<script setup lang="ts">
import {
  computed,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from 'vue'

import {
  useRoute,
  useRouter,
} from 'vue-router'

import {
  getCard,
  getNote,
  nextNoteRequestID,
  openCardFolder,
} from '../api/api'

import ChevronLeftIcon from '../components/icons/ChevronLeftIcon.vue'
import EllipsisIcon from '../components/icons/EllipsisIcon.vue'
import FolderOpenIcon from '../components/icons/FolderOpenIcon.vue'
import RefreshIcon from '../components/icons/RefreshIcon.vue'
import TocIcon from '../components/icons/TocIcon.vue'

import NoteRenderer from '../components/NoteRenderer.vue'
import TocPopover from '../components/TocPopover.vue'

const route = useRoute()
const router = useRouter()


// 当前 Card / Note 直接以路由参数为准，避免额外维护 active 状态。
const cardId = computed(() => {
  return route.params.card as string
})

const noteId = computed(() => {
  return route.params.note as string | undefined
})

const cardData = ref<any>(null)
const noteData = ref<any>(null)

const loadingCard = ref(false)
const loadingNote = ref(false)

// 当前组件最新的 Note 请求序号。
let latestNoteRequestID = 0

const showMenu = ref(false)
const showToc = ref(false)

const menuRef = ref<HTMLElement | null>(null)
const tocRef = ref<HTMLElement | null>(null)

// Reader 是真正发生滚动的容器。
const readerRef = ref<HTMLElement | null>(null)

const noteRendererRef = ref<{
  scrollToHeading: (id: string) => void
  getActiveHeading: (
      readerTop: number,
      threshold?: number,
  ) => string | null
} | null>(null)

const headings = ref<Array<{
  id: string
  text: string
  level: number
}>>([])

const activeHeadingId = ref('')

// scroll 事件频率很高，只在下一帧计算一次当前章节。
let scrollFrame: number | null = null

const notes = computed(() => {
  return cardData.value?.notes ?? []
})

const cardTitle = computed(() => {
  return cardData.value?.title ?? cardId.value
})

const loadCard = async (
    preferredNoteId?: string,
) => {
  loadingCard.value = true

  try {
    cardData.value = await getCard(cardId.value)

    if (!cardData.value) {
      noteData.value = null
      headings.value = []
      return
    }

    const cardNotes = cardData.value.notes ?? []

    // 空 Card 不保留无效的 Note 路由。
    if (cardNotes.length === 0) {
      noteData.value = null
      headings.value = []

      if (noteId.value) {
        await router.replace({
          name: 'card',
          params: {
            card: cardId.value,
          },
        })
      }

      return
    }

    /*
     * 刷新时优先恢复刷新前正在查看的 Note；
     * 普通初始化时使用当前路由中的 noteId。
     */
    const targetNoteId =
        preferredNoteId ?? noteId.value

    const targetNoteExists = cardNotes.some(
        (item: any) => item.id === targetNoteId,
    )

    if (targetNoteExists) {
      if (noteId.value !== targetNoteId) {
        await router.replace({
          name: 'note',
          params: {
            card: cardId.value,
            note: targetNoteId,
          },
        })
      }

      return
    }

    // 当前 Note 已不存在时才回退到第一篇。
    await router.replace({
      name: 'note',
      params: {
        card: cardId.value,
        note: cardNotes[0].id,
      },
    })
  } finally {
    loadingCard.value = false
  }
}

const loadNote = async () => {
  const requestID = nextNoteRequestID()
  latestNoteRequestID = requestID

  // 切换 Note 时先清空旧 TOC，避免加载期间显示上一篇目录。
  headings.value = []
  activeHeadingId.value = ''
  showToc.value = false

  if (!noteId.value) {
    noteData.value = null
    loadingNote.value = false
    return
  }

  loadingNote.value = true

  try {
    const result = await getNote(
        cardId.value,
        noteId.value,
        requestID,
    )

    // 过期请求不允许更新当前文档。
    if (requestID !== latestNoteRequestID) {
      return
    }

    noteData.value = result
  } catch (error) {
    // 忽略过期请求产生的异常。
    if (requestID !== latestNoteRequestID) {
      return
    }

    noteData.value = null
    console.error('Failed to load note:', error)
  } finally {
    // 只有最新请求才能结束加载状态。
    if (requestID === latestNoteRequestID) {
      loadingNote.value = false
    }
  }
}

const openNote = (id: string) => {
  if (id === noteId.value) {
    return
  }

  router.push({
    name: 'note',
    params: {
      card: cardId.value,
      note: id,
    },
  })
}

const back = () => {
  router.push({
    name: 'home',
  })
}

const handleOpenFolder = async () => {
  showMenu.value = false

  await openCardFolder(cardId.value)
}

const handleRefresh = async () => {
  showMenu.value = false

  // 刷新前固定当前 Note，重新扫描后优先恢复阅读位置。
  const currentNoteId = noteId.value

  await loadCard(currentNoteId)

  /*
   * 当前 Note 仍存在时路由不会变化，需要主动重新读取正文。
   * 如果 Note 已被删除，loadCard 会切换到第一篇，
   * 对应的 route watch 会负责加载新的 Note。
   */
  const currentNoteStillExists =
      currentNoteId &&
      notes.value.some(
          (item: any) => item.id === currentNoteId,
      )

  if (currentNoteStillExists) {
    await loadNote()
  }
}

// NoteRenderer 每次重新渲染正文后都会重新生成 TOC。
const updateActiveHeading = () => {
  if (
      !readerRef.value ||
      !noteRendererRef.value
  ) {
    return
  }

  const readerTop =
      readerRef.value.getBoundingClientRect().top

  const activeId =
      noteRendererRef.value.getActiveHeading(
          readerTop,
          100,
      )

  if (activeId) {
    activeHeadingId.value = activeId
  }
}

const scheduleActiveHeadingUpdate = () => {
  if (scrollFrame !== null) {
    return
  }

  scrollFrame = requestAnimationFrame(() => {
    scrollFrame = null
    updateActiveHeading()
  })
}

// NoteRenderer 重新生成正文后，同时重新初始化当前章节。
const handleTocChange = (
    items: Array<{
      id: string
      text: string
      level: number
    }>,
) => {
  headings.value = items

  activeHeadingId.value =
      items[0]?.id ?? ''

  scheduleActiveHeadingUpdate()
}

const handleReaderScroll = () => {
  scheduleActiveHeadingUpdate()
}

const handleTocSelect = (id: string) => {
  activeHeadingId.value = id
  noteRendererRef.value?.scrollToHeading(id)
}

// Card 菜单和 TOC 都属于临时浮层，同时只保留一个。
const toggleMenu = () => {
  showMenu.value = !showMenu.value

  if (showMenu.value) {
    showToc.value = false
  }
}

const toggleToc = () => {
  showToc.value = !showToc.value

  if (showToc.value) {
    showMenu.value = false
  }
}

const closePopovers = () => {
  showMenu.value = false
  showToc.value = false
}

// 点击浮层外部时关闭对应浮层。
const handlePointerDown = (event: PointerEvent) => {
  const target = event.target as Node

  if (
      showMenu.value &&
      menuRef.value &&
      !menuRef.value.contains(target)
  ) {
    showMenu.value = false
  }

  if (
      showToc.value &&
      tocRef.value &&
      !tocRef.value.contains(target)
  ) {
    showToc.value = false
  }
}

const handleKeyDown = (event: KeyboardEvent) => {
  if (event.key === 'Escape') {
    closePopovers()
  }
}

/*
 * Card 路由变化时重新扫描 Card 元数据和 Note 列表。
 * immediate 负责首次进入页面时的初始化。
 */
watch(
    cardId,
    () => {
      loadCard()
    },
    {
      immediate: true,
    },
)

/*
 * Vue Router 会复用 Card.vue 实例。
 * Note 参数变化时需要显式重新读取正文。
 */
watch(
    [cardId, noteId],
    () => {
      loadNote()
    },
    {
      immediate: true,
    },
)

onMounted(() => {
  document.addEventListener(
      'pointerdown',
      handlePointerDown,
  )

  document.addEventListener(
      'keydown',
      handleKeyDown,
  )
})

onBeforeUnmount(() => {

  // 使当前组件所有未完成的 Note 请求失效。
  latestNoteRequestID = 0

  document.removeEventListener(
      'pointerdown',
      handlePointerDown,
  )

  document.removeEventListener(
      'keydown',
      handleKeyDown,
  )

  if (scrollFrame !== null) {
    cancelAnimationFrame(scrollFrame)
  }
})
</script>

<template>
  <main
      class="
      flex h-screen flex-col
      overflow-hidden
      bg-[#f5f5f6]
      text-neutral-900
    "
  >
    <!-- 顶部栏 -->
    <header
        class="
        flex h-14 shrink-0
        items-center
        border-b border-neutral-200
        bg-[#fafafa]
        px-4
      "
    >
      <button
          type="button"
          title="返回"
          class="
          flex size-8 items-center justify-center
          rounded-lg
          text-neutral-600
          transition-colors
          hover:bg-neutral-200/70
          hover:text-neutral-900
        "
          @click="back"
      >
        <ChevronLeftIcon class="size-[18px]" />
      </button>

      <h1
          class="
          ml-2
          truncate
          text-[17px]
          font-semibold
          tracking-tight
        "
          :title="cardTitle"
      >
        {{ cardTitle }}
      </h1>

      <div class="flex-1" />

      <!-- 当前 Card 操作 -->
      <div
          ref="menuRef"
          class="relative"
      >
        <button
            type="button"
            title="更多"
            class="
            flex size-8 items-center justify-center
            rounded-lg
            text-neutral-600
            transition-colors
            hover:bg-neutral-200/70
            hover:text-neutral-900
          "
            @click="toggleMenu"
        >
          <EllipsisIcon class="size-[18px]" />
        </button>

        <div
            v-if="showMenu"
            class="
            absolute right-0 top-10 z-30
            w-48
            rounded-xl
            border border-neutral-200
            bg-white
            p-1.5
            shadow-[0_14px_40px_rgba(0,0,0,0.12)]
          "
        >
          <button
              type="button"
              class="
              flex w-full items-center gap-2.5
              rounded-lg
              px-3 py-2
              text-left text-sm
              text-neutral-700
              transition-colors
              hover:bg-neutral-100
            "
              @click="handleOpenFolder"
          >
            <FolderOpenIcon
                class="
                size-4
                shrink-0
                text-neutral-500
              "
            />

            <span>
              打开所在文件夹
            </span>
          </button>

          <button
              type="button"
              class="
              flex w-full items-center gap-2.5
              rounded-lg
              px-3 py-2
              text-left text-sm
              text-neutral-700
              transition-colors
              hover:bg-neutral-100
            "
              @click="handleRefresh"
          >
            <RefreshIcon
                class="
                size-4
                shrink-0
                text-neutral-500
              "
            />

            <span>
              刷新
            </span>
          </button>
        </div>
      </div>
    </header>

    <div
        class="
        flex min-h-0 flex-1
        overflow-hidden
      "
    >
      <!-- Note 列表 -->
      <aside
          class="
          w-52 shrink-0
          overflow-y-auto
          border-r border-neutral-200
          bg-[#f7f7f8]
          p-3
        "
      >
        <template v-if="loadingCard">
          <div
              class="
              px-3 py-2.5
              text-sm
              text-neutral-400
            "
          >
            加载中...
          </div>
        </template>

        <template v-else-if="notes.length">
          <button
              v-for="item in notes"
              :key="item.id"
              :title="item.title"
              type="button"
              class="
              mb-0.5
              block w-full
              truncate
              rounded-lg
              px-3 py-2.5
              text-left text-sm
              text-neutral-700
              transition-colors
              hover:bg-neutral-200/60
              hover:text-neutral-950
            "
              :class="
              noteId === item.id
                ? 'bg-neutral-200 font-medium text-neutral-950'
                : ''
            "
              @click="openNote(item.id)"
          >
            {{ item.title }}
          </button>
        </template>

        <template v-else>
          <div
              class="
              px-3 py-2.5
              text-sm
              text-neutral-400
            "
          >
            暂无笔记
          </div>
        </template>
      </aside>

      <!-- Note 阅读区 -->
      <section
          ref="readerRef"
          class="
          relative
          min-w-0 flex-1
          overflow-y-auto
          bg-white
        "
          @scroll="handleReaderScroll"
      >
        <!-- TOC 按钮和浮层共享 ref，用于统一处理点击外部。 -->
        <div ref="tocRef">
          <button
              v-if="noteData && headings.length"
              type="button"
              title="本页目录"
              class="
              fixed
              right-6 top-20 z-20
              flex size-9 items-center justify-center
              rounded-lg
              border border-neutral-200
              bg-white
              text-neutral-600
              shadow-[0_3px_12px_rgba(0,0,0,0.06)]
              transition-colors
              hover:bg-neutral-50
              hover:text-neutral-900
            "
              @click="toggleToc"
          >
            <TocIcon class="size-[17px]" />
          </button>

          <div
              v-if="
              showToc &&
              noteData &&
              headings.length
            "
              class="
              fixed
              right-6 top-32 z-20
            "
          >
            <TocPopover
                :headings="headings"
                :active-id="activeHeadingId"
                @select="handleTocSelect"
            />
          </div>
        </div>

        <article
            class="
              mx-auto
              w-4/5
              max-w-[1100px]
              py-10
            "
        >
          <div
              v-if="loadingNote"
              class="
              flex min-h-[60vh]
              items-center justify-center
              text-sm
              text-neutral-400
            "
          >
            加载中...
          </div>

          <!--
            NoteRenderer 维护 Shadow DOM。
            Card 只负责传递 HTML/CSS 和接收 TOC 数据。
          -->
          <NoteRenderer
              v-else-if="noteData"
              ref="noteRendererRef"
              :html="noteData.html"
              :css="noteData.css"
              @toc-change="handleTocChange"
              @layout-change="scheduleActiveHeadingUpdate"
          />

          <div
              v-else
              class="
              flex min-h-[60vh]
              items-center justify-center
              text-sm
              text-neutral-400
            "
          >
            暂无内容
          </div>
        </article>
      </section>
    </div>
  </main>
</template>
