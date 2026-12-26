<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from 'vue'
import {
  ListTree,
  RefreshCw,
  Settings,
  Wrench,
} from 'lucide-vue-next'

import Explorer from './Explorer.vue'

const props = defineProps<{
  mode: 'reader' | 'toolkit'
  currentPath: string
  rendering: boolean
  settingsOpen: boolean
}>()

const emit = defineEmits<{
  select: [path: string]
  refresh: []
  settings: []
  toggleMode: []
}>()

const explorerOpen = ref(false)

function toggleExplorer() {
  if (props.mode !== 'reader') return

  explorerOpen.value = !explorerOpen.value
}

function toggleMode() {
  explorerOpen.value = false

  emit('toggleMode')
}

function selectDocument(path: string) {
  emit('select', path)
}

// 离开 Reader 模式时关闭目录面板。
watch(
    () => props.mode,
    mode => {
      if (mode !== 'reader') {
        explorerOpen.value = false
      }
    }
)

function handleKeyDown(event: KeyboardEvent) {
  if (props.settingsOpen || event.defaultPrevented) return

  if (
      !event.ctrlKey ||
      event.shiftKey ||
      event.altKey ||
      event.metaKey
  ) return

  switch (event.code) {
    case 'KeyN':
      event.preventDefault()

      if (!event.repeat) {
        toggleExplorer()
      }
      break

    case 'KeyT':
      event.preventDefault()

      if (!event.repeat) {
        toggleMode()
      }
      break
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeyDown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeyDown)
})
</script>

<template>
  <footer
      class="relative z-10 flex h-7 shrink-0 items-center gap-2 px-2 select-none"
  >
    <template v-if="mode === 'reader'">
      <!-- Dismiss Layer -->
      <div
          v-if="explorerOpen"
          class="fixed inset-0 z-10"
          @click="explorerOpen = false"
      />

      <!-- Explorer -->
      <Transition
          enter-active-class="transition duration-100 ease-out"
          enter-from-class="translate-y-1 opacity-0"
          enter-to-class="translate-y-0 opacity-100"
          leave-active-class="transition duration-100 ease-in"
          leave-from-class="translate-y-0 opacity-100"
          leave-to-class="translate-y-1 opacity-0"
      >
        <Explorer
            v-if="explorerOpen"
            :current-path="currentPath"
            class="absolute bottom-full left-2 z-20 mb-1.5"
            @select="selectDocument"
        />
      </Transition>

      <!-- Reader Actions -->
      <div class="flex items-center gap-1">
        <button
            title="Explorer (Ctrl+N)"
            :aria-expanded="explorerOpen"
            class="relative z-30 cursor-pointer rounded p-0.5 text-zinc-500 transition-colors hover:bg-black/5 hover:text-zinc-900"
            :class="{ 'bg-black/5 text-zinc-900': explorerOpen }"
            @click="toggleExplorer"
        >
          <ListTree :size="16" />
        </button>

        <button
            title="Refresh"
            :disabled="rendering"
            class="cursor-pointer rounded p-0.5 text-zinc-500 transition-colors hover:bg-black/5 hover:text-zinc-900 disabled:cursor-default disabled:hover:bg-transparent disabled:hover:text-zinc-500"
            @click="emit('refresh')"
        >
          <RefreshCw
              :size="16"
              :class="{ 'animate-spin': rendering }"
          />
        </button>

        <button
            title="Settings"
            class="cursor-pointer rounded p-0.5 text-zinc-500 transition-colors hover:bg-black/5 hover:text-zinc-900"
            @click="explorerOpen = false; emit('settings')"
        >
          <Settings :size="16" />
        </button>
      </div>

      <!-- Separator -->
      <div class="h-3 w-px shrink-0 bg-black/10" />

      <!-- Document Path -->
      <div class="min-w-0 flex-1 truncate text-xs text-zinc-500">
        {{ currentPath }}
      </div>
    </template>

    <!-- Toolkit Toggle -->
    <button
        title="Toggle Toolkit (Ctrl+T)"
        :aria-pressed="mode === 'toolkit'"
        class="relative z-30 ml-auto shrink-0 cursor-pointer rounded p-0.5 text-zinc-500 transition-colors hover:bg-black/5 hover:text-zinc-900"
        :class="{ 'bg-black/5 text-zinc-900': mode === 'toolkit' }"
        @click="toggleMode"
    >
      <Wrench :size="16" />
    </button>
  </footer>
</template>