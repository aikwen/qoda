<script setup lang="ts">
import { onMounted, ref } from 'vue'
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

let requestId = 0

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

  activeDirectory.value = path
  documents.value = []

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

function selectDocument(path: string) {
  emit('select', path)
}

onMounted(() => {
  loadDirectories().catch(error => {
    console.error('Failed to list directories:', error)
  })
})
</script>

<template>
  <div
      class="grid h-56 w-80 max-w-[calc(100vw-16px)] grid-cols-[112px_minmax(0,1fr)] overflow-hidden rounded-lg border border-zinc-200 bg-white shadow-lg"
  >
    <!-- Directories -->
    <div class="explorer-scroll min-h-0 overflow-y-auto border-r border-zinc-200 bg-zinc-50 p-1">
      <button
          v-for="dir in directories"
          :key="dir.path"
          :title="dir.name"
          class="flex w-full cursor-pointer items-center justify-between rounded px-2 py-1.5 text-left text-xs transition-colors hover:bg-zinc-200/60"
          :class="activeDirectory === dir.path
          ? 'bg-zinc-200 font-medium text-zinc-900'
          : 'text-zinc-600'"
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
    <div class="explorer-scroll min-h-0 overflow-y-auto p-1">
      <button
          v-for="doc in documents"
          :key="doc.path"
          :title="doc.name"
          class="block w-full cursor-pointer truncate rounded px-2 py-1.5 text-left text-xs transition-colors hover:bg-zinc-100"
          :class="currentPath === doc.path
          ? 'bg-zinc-100 font-medium text-zinc-900'
          : 'text-zinc-600'"
          @click="selectDocument(doc.path)"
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
  background: transparent;
  border-radius: 999px;
}

.explorer-scroll:hover::-webkit-scrollbar-thumb {
  background: #d4d4d8;
}

.explorer-scroll::-webkit-scrollbar-thumb:hover {
  background: #a1a1aa;
}
</style>