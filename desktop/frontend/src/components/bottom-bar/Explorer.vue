<script setup lang="ts">
import { nextTick, onMounted, ref } from 'vue'
import { ChevronRight } from 'lucide-vue-next'

import {
  listDirectories,
  type Directory,
} from '../../api/directory'

import {
  listDocuments,
  type Document,
} from '../../api/document'

const props = defineProps<{
  currentPath: string
}>()

const emit = defineEmits<{
  select: [path: string]
}>()

const directories = ref<Directory[]>([])
const documents = ref<Document[]>([])
const activeDirectory = ref('')

// 键盘导航状态。
const explorerRef = ref<HTMLElement | null>(null)
const activeColumn = ref<'directory' | 'document'>('directory')
const activeDocumentIndex = ref(-1)

let requestId = 0

// 聚焦当前导航项，并确保其处于可视区域。
async function focusActiveItem() {
  await nextTick()

  const root = explorerRef.value

  if (!root || !root.contains(document.activeElement)) return

  const item = root.querySelector<HTMLElement>(
      '[data-keyboard-active="true"]'
  )

  item?.focus({ preventScroll: true })
  item?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
}

// 加载一级目录，并恢复当前笔记所在的目录。
async function loadDirectories() {
  directories.value = await listDirectories('.')

  const currentDirectory = props.currentPath
      .split('/')
      .slice(0, -1)
      .join('/')

  const target = directories.value.find(
      dir => dir.path === currentDirectory
  ) ?? directories.value[0]

  if (target) {
    await selectDirectory(target.path)
  }
}

// 查询指定目录下的文档。
async function selectDirectory(path: string) {
  const id = ++requestId

  activeColumn.value = 'directory'
  activeDirectory.value = path
  activeDocumentIndex.value = -1
  documents.value = []

  void focusActiveItem()

  try {
    const result = await listDocuments(path)

    // 忽略已过期的查询结果。
    if (id !== requestId) {
      return
    }

    documents.value = result
  } catch (error) {
    if (id === requestId) {
      console.error('Failed to list documents:', error)
    }
  }
}

// 移动当前导航项。
function moveActiveItem(offset: number) {
  if (activeColumn.value === 'directory') {
    const index = directories.value.findIndex(
        dir => dir.path === activeDirectory.value
    )

    const target = directories.value[index + offset]

    if (target) {
      void selectDirectory(target.path)
    }

    return
  }

  const index = activeDocumentIndex.value + offset

  if (index >= 0 && index < documents.value.length) {
    activeDocumentIndex.value = index
    void focusActiveItem()
  }
}

// 进入右侧文档列表。
function enterDocuments() {
  if (documents.value.length === 0) return

  activeColumn.value = 'document'
  activeDocumentIndex.value = 0

  void focusActiveItem()
}

// 返回左侧目录列表。
function backToDirectories() {
  activeColumn.value = 'directory'
  activeDocumentIndex.value = -1

  void focusActiveItem()
}

// 确认打开文档。
function selectDocument(path: string, index: number) {
  activeColumn.value = 'document'
  activeDocumentIndex.value = index

  emit('select', path)

  void focusActiveItem()
}

// 处理面板内部的键盘导航。
function handleKeyDown(event: KeyboardEvent) {
  if (
      event.defaultPrevented ||
      event.isComposing ||
      event.ctrlKey ||
      event.altKey ||
      event.metaKey ||
      event.shiftKey
  ) return

  switch (event.key) {
    case 'ArrowUp':
      event.preventDefault()
      moveActiveItem(-1)
      break

    case 'ArrowDown':
      event.preventDefault()
      moveActiveItem(1)
      break

    case 'ArrowRight':
      event.preventDefault()

      if (activeColumn.value === 'directory') {
        enterDocuments()
      }
      break

    case 'ArrowLeft':
      event.preventDefault()

      if (activeColumn.value === 'document') {
        backToDirectories()
      }
      break

    case 'Enter': {
      event.preventDefault()

      if (event.repeat) return

      if (activeColumn.value === 'directory') {
        enterDocuments()
      } else {
        const doc = documents.value[activeDocumentIndex.value]

        if (doc) {
          selectDocument(doc.path, activeDocumentIndex.value)
        }
      }
      break
    }
  }
}

onMounted(() => {
  explorerRef.value?.focus({ preventScroll: true })

  loadDirectories().catch(error => {
    console.error('Failed to list directories:', error)
  })
})
</script>

<template>
  <div
      ref="explorerRef"
      tabindex="-1"
      class="grid h-56 w-80 max-w-[calc(100vw-16px)] grid-cols-[112px_minmax(0,1fr)] overflow-hidden rounded-lg bg-[#e7e8ec] p-1 shadow-lg outline-none"
      @keydown="handleKeyDown"
  >
    <!-- Directories -->
    <div class="explorer-scroll min-h-0 overflow-y-auto p-1">
      <button
          v-for="dir in directories"
          :key="dir.path"
          :title="dir.name"
          :data-keyboard-active="
            activeColumn === 'directory' &&
            activeDirectory === dir.path
          "
          tabindex="-1"
          class="flex w-full cursor-pointer items-center justify-between rounded-md px-2 py-1.5 text-left text-xs outline-none transition-colors"
          :class="[
            activeDirectory === dir.path
              ? 'bg-black/5 font-medium text-zinc-900'
              : 'text-zinc-600 hover:bg-black/5',

            activeColumn === 'directory' &&
            activeDirectory === dir.path
              ? 'ring-1 ring-inset ring-zinc-400'
              : ''
          ]"
          @click="selectDirectory(dir.path)"
      >
        <span class="truncate">{{ dir.name }}</span>

        <ChevronRight
            v-if="activeDirectory === dir.path"
            :size="12"
            class="shrink-0"
        />
      </button>
    </div>

    <!-- Documents -->
    <div
        class="explorer-scroll min-h-0 overflow-y-auto rounded-md bg-white p-1"
    >
      <button
          v-for="(doc, index) in documents"
          :key="doc.path"
          :title="doc.name"
          :data-keyboard-active="
            activeColumn === 'document' &&
            activeDocumentIndex === index
          "
          tabindex="-1"
          class="block w-full cursor-pointer truncate rounded-md px-2 py-1.5 text-left text-xs outline-none transition-colors"
          :class="[
            currentPath === doc.path
              ? 'bg-zinc-100 font-medium text-zinc-900'
              : 'text-zinc-600 hover:bg-zinc-50',

            activeColumn === 'document' &&
            activeDocumentIndex === index
              ? 'ring-1 ring-inset ring-zinc-400'
              : ''
          ]"
          @click="selectDocument(doc.path, index)"
      >
        {{ doc.name.replace(/\.adoc$/, '') }}
      </button>
    </div>
  </div>
</template>


<style scoped>
.explorer-scroll::-webkit-scrollbar {
  width: 4px;
}

.explorer-scroll::-webkit-scrollbar-track {
  background: transparent;
}

.explorer-scroll::-webkit-scrollbar-thumb {
  background: #e4e4e7;
  border-radius: 999px;
}

.explorer-scroll::-webkit-scrollbar-thumb:hover {
  background: #a1a1aa;
}
</style>