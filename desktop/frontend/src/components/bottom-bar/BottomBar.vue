<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import {
  ListTree,
  RefreshCw,
  Settings,
} from 'lucide-vue-next'

import Explorer from './Explorer.vue'

const props = defineProps<{
  currentPath: string
  rendering: boolean
  settingsOpen: boolean
}>()

const emit = defineEmits<{
  select: [path: string]
  refresh: []
  settings: []
}>()

const explorerOpen = ref(false)

function toggleExplorer() {
  explorerOpen.value = !explorerOpen.value
}

function selectDocument(path: string) {
  emit('select', path)
}

function handleKeyDown(event: KeyboardEvent) {
  if (props.settingsOpen || event.defaultPrevented) return

  if (
      event.ctrlKey &&
      !event.shiftKey &&
      !event.altKey &&
      !event.metaKey &&
      event.code === 'KeyN'
  ) {
    event.preventDefault()

    if (event.repeat) return

    toggleExplorer()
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

    <!-- Actions -->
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
  </footer>
</template>