<script setup lang="ts">
import { X, FolderOpen, ExternalLink } from 'lucide-vue-next'

defineProps<{
  dataPath: string
  shortcut: string
}>()

const emit = defineEmits<{
  close: []
  browse: []
  editShortcut: []
  openRepository: []
}>()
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
            <X :size="18" />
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
                  {{ dataPath }}
                </div>
              </div>

              <button
                  title="Choose directory"
                  class="flex shrink-0 cursor-pointer items-center gap-1.5 rounded-md bg-zinc-200 px-2.5 py-1.5 text-xs text-zinc-600 transition-colors hover:bg-zinc-300"
                  @click="emit('browse')"
              >
                <FolderOpen :size="14" />
                Browse
              </button>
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
                  class="shrink-0 cursor-pointer rounded-md bg-zinc-200 px-2.5 py-1.5 text-xs text-zinc-600 transition-colors hover:bg-zinc-300"
                  @click="emit('editShortcut')"
              >
                {{ shortcut }}
              </button>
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
                <ExternalLink :size="12" />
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