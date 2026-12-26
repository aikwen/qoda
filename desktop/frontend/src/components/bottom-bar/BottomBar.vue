<script setup lang="ts">
import {
  ListTree,
  RefreshCw,
  Settings,
  Wrench,
  Notebook,
} from 'lucide-vue-next'

import Explorer from './Explorer.vue'

defineProps<{
  mode: 'reader' | 'toolkit'
  currentPath: string
  rendering: boolean
  explorerOpen: boolean
}>()

const emit = defineEmits<{
  select: [path: string]
  refresh: []
  settings: []
  toggleExplorer: []
  closeExplorer: []
  toggleMode: []
}>()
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
          @click="emit('closeExplorer')"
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
            @select="emit('select', $event)"
        />
      </Transition>

      <!-- Reader Actions -->
      <div class="flex items-center gap-1">
        <button
            title="Explorer (Ctrl+N)"
            :aria-expanded="explorerOpen"
            class="relative z-30 cursor-pointer rounded p-0.5 text-zinc-500 transition-colors hover:bg-black/5 hover:text-zinc-900"
            :class="{ 'bg-black/5 text-zinc-900': explorerOpen }"
            @click="emit('toggleExplorer')"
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
            @click="emit('settings')"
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
        :title="mode === 'reader'
      ? 'Switch to Toolkit (Ctrl+T)'
      : 'Switch to Reader (Ctrl+T)'"
        class="relative z-30 ml-auto shrink-0 cursor-pointer rounded p-0.5 text-zinc-500 transition-colors hover:bg-black/5 hover:text-zinc-900"
        @click="emit('toggleMode')"
    >
      <Wrench v-if="mode === 'reader'" :size="16" />
      <Notebook v-else :size="16" />
    </button>
  </footer>
</template>