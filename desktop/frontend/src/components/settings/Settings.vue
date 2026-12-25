<script setup lang="ts">
import {ref} from 'vue'
import {ExternalLink, FolderOpen, X} from 'lucide-vue-next'

defineProps<{
  dataPath: string
  shortcut: string
  shortcutSaving: boolean
  shortcutError: string
  dataPathSaving: boolean
  dataPathError: string
}>()

const emit = defineEmits<{
  close: []
  browse: []
  editShortcut: [shortcut: string]
  openRepository: []
}>()

const recording = ref(false)

// 捕获快捷键组合。
function captureShortcut(event: KeyboardEvent) {
  if (!recording.value) return

  event.preventDefault()
  event.stopPropagation()

  if (event.repeat) return

  if (event.key === 'Escape') {
    recording.value = false
    return
  }

  const keys: string[] = []

  if (event.ctrlKey) keys.push('Ctrl')
  if (event.altKey) keys.push('Alt')
  if (event.shiftKey) keys.push('Shift')

  // 至少包含 Ctrl 或 Alt 修饰键。
  if (!event.ctrlKey && !event.altKey) return

  // 暂时支持字母、数字和 F1-F12。
  let key: string

  if (/^Key[A-Z]$/.test(event.code)) {
    key = event.code.slice(3)
  } else if (/^Digit[0-9]$/.test(event.code)) {
    key = event.code.slice(5)
  } else if (/^F([1-9]|1[0-2])$/.test(event.code)) {
    key = event.code
  } else {
    return
  }

  keys.push(key)

  recording.value = false

  emit('editShortcut', keys.join('+'))
}
</script>

<template>
  <Teleport to="body">
    <!-- Backdrop -->
    <div
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/20 p-4"
        @click.self="emit('close')"
    >
      <!-- Settings -->
      <section
          role="dialog"
          aria-modal="true"
          aria-labelledby="settings-title"
          class="flex max-h-full w-[480px] max-w-full flex-col overflow-hidden rounded-xl bg-white shadow-xl"
      >
        <!-- Header -->
        <header class="flex shrink-0 items-center justify-between px-5 py-4">
          <h2
              id="settings-title"
              class="text-base font-medium text-zinc-800"
          >
            Settings
          </h2>

          <button
              title="Close"
              class="cursor-pointer rounded-md p-1 text-zinc-500 transition-colors hover:bg-zinc-100 hover:text-zinc-900"
              @click="emit('close')"
          >
            <X :size="18"/>
          </button>
        </header>

        <!-- Content -->
        <div class="settings-scroll min-h-0 space-y-5 overflow-y-auto px-5 pb-5">
          <!-- Workspace -->
          <section>
            <h3 class="mb-2 px-1 text-xs text-zinc-500">
              Workspace
            </h3>

            <div class="flex items-center gap-3 rounded-lg bg-zinc-100 p-3">
              <div class="min-w-0 flex-1">
                <div class="text-sm text-zinc-800">
                  Data directory
                </div>

                <div
                    :title="dataPath"
                    class="mt-1 truncate text-xs text-zinc-500"
                >
                  {{ dataPath || 'Not configured' }}
                </div>
              </div>

              <button
                  title="Choose directory"
                  :disabled="dataPathSaving || shortcutSaving"
                  class="flex shrink-0 cursor-pointer items-center gap-1.5 rounded-md bg-zinc-200 px-2.5 py-1.5 text-xs text-zinc-600 transition-colors hover:bg-zinc-300 disabled:cursor-default disabled:opacity-60 disabled:hover:bg-zinc-200"
                  @click="emit('browse')"
              >
                <FolderOpen :size="14" />
                {{ dataPathSaving ? 'Processing...' : 'Browse' }}
              </button>
            </div>

            <div
                v-if="dataPathError"
                class="mt-2 px-1 text-xs text-red-500"
            >
              {{ dataPathError }}
            </div>
          </section>

          <!-- Shortcut -->
          <section>
            <h3 class="mb-2 px-1 text-xs text-zinc-500">
              Shortcut
            </h3>

            <div class="flex items-center justify-between gap-3 rounded-lg bg-zinc-100 p-3">
    <span class="text-sm text-zinc-800">
      Toggle window
    </span>

              <button
                  :disabled="shortcutSaving || dataPathSaving"
                  :aria-pressed="recording"
                  class="shrink-0 cursor-pointer rounded-md px-2.5 py-1.5 text-xs transition-colors disabled:cursor-default disabled:opacity-60"
                  :class="recording
          ? 'bg-zinc-300 text-zinc-900'
          : 'bg-zinc-200 text-zinc-600 hover:bg-zinc-300'"
                  @click="recording = !recording"
                  @keydown="captureShortcut"
                  @blur="recording = false"
              >
                {{
                  shortcutSaving
                      ? 'Saving...'
                      : recording
                          ? 'Press shortcut...'
                          : shortcut
                }}
              </button>
            </div>

            <div
                v-if="shortcutError"
                class="mt-2 px-1 text-xs text-red-500"
            >
              {{ shortcutError }}
            </div>
          </section>

          <!-- About -->
          <section>
            <h3 class="mb-2 px-1 text-xs text-zinc-500">
              About
            </h3>

            <div class="flex items-center justify-between rounded-lg bg-zinc-100 p-3">
              <span class="text-sm text-zinc-800">
                Qoda
              </span>

              <button
                  class="flex cursor-pointer items-center gap-1.5 rounded-md px-2 py-1 text-xs text-zinc-500 transition-colors hover:bg-zinc-200 hover:text-zinc-900"
                  @click="emit('openRepository')"
              >
                GitHub
                <ExternalLink :size="12"/>
              </button>
            </div>
          </section>
        </div>
      </section>
    </div>
  </Teleport>
</template>

<style scoped>
.settings-scroll::-webkit-scrollbar {
  width: 4px;
}

.settings-scroll::-webkit-scrollbar-track {
  background: transparent;
}

.settings-scroll::-webkit-scrollbar-thumb {
  background: #e4e4e7;
  border-radius: 999px;
}

.settings-scroll::-webkit-scrollbar-thumb:hover {
  background: #a1a1aa;
}
</style>