<script setup lang="ts">
import { computed, ref, watch, onBeforeUnmount } from 'vue'
import { Copy, Check, CircleAlert } from 'lucide-vue-next'

import { highlightJson } from '../../lib/highlight'

const props = withDefaults(defineProps<{
  code: string
  title?: string
  language?: 'json' | 'text'
  height?: string
  fill?: boolean
}>(), {
  title: 'Output',
  language: 'text',
  height: '192px',
  fill: false,
})

const copyStatus = ref<'idle' | 'copied' | 'error'>('idle')

let copyTimer: ReturnType<typeof setTimeout> | undefined

function resetCopyStatus() {
  if (copyTimer !== undefined) {
    clearTimeout(copyTimer)
    copyTimer = undefined
  }

  copyStatus.value = 'idle'
}

// 根据语言类型生成高亮内容。
const tokens = computed(() => {
  if (props.language === 'json') {
    return highlightJson(props.code)
  }

  return [{
    text: props.code,
    className: '',
  }]
})

// 内容变化时重置复制状态。
watch(() => props.code, resetCopyStatus)

// 复制原始代码。
async function copy() {
  if (!props.code) return

  resetCopyStatus()

  const code = props.code

  try {
    await navigator.clipboard.writeText(code)

    if (props.code !== code) return

    copyStatus.value = 'copied'
  } catch {
    if (props.code !== code) return

    copyStatus.value = 'error'
  }

  if (copyTimer !== undefined) {
    clearTimeout(copyTimer)
  }

  copyTimer = setTimeout(resetCopyStatus, 1500)
}

// 组件销毁时清理定时器。
onBeforeUnmount(resetCopyStatus)
</script>

<template>
  <div
      class="flex min-h-0 min-w-0 flex-col overflow-hidden rounded-md border border-[#d4d4d8] bg-white shadow-[0_1px_0_rgba(31,35,40,0.04)]"
      :class="{ 'flex-1': fill }"
  >
    <!-- Toolbar -->
    <div
        class="flex h-9 shrink-0 select-none items-center justify-between border-b border-[#d4d4d8] bg-[#f6f8fa] px-3"
    >
      <!-- Title -->
      <span class="truncate text-sm font-semibold text-zinc-800">
        {{ title }}
      </span>

      <!-- Actions -->
      <div class="flex shrink-0 items-center gap-3">
        <span class="font-mono text-[10px] uppercase text-zinc-400">
          {{ language }}
        </span>

        <button
            type="button"
            :title="copyStatus === 'copied'
              ? 'Copied'
              : copyStatus === 'error'
                ? 'Failed to copy'
                : 'Copy'"
            aria-label="Copy code"
            :disabled="!code"
            class="cursor-pointer rounded p-1 text-zinc-500 transition-colors hover:bg-zinc-200 hover:text-zinc-900 disabled:cursor-default disabled:opacity-30"
            @click="copy"
        >
          <Check
              v-if="copyStatus === 'copied'"
              :size="14"
              class="text-green-600"
          />

          <CircleAlert
              v-else-if="copyStatus === 'error'"
              :size="14"
              class="text-red-500"
          />

          <Copy
              v-else
              :size="14"
          />
        </button>
      </div>
    </div>

    <!-- Code -->
    <pre
        tabindex="0"
        :aria-label="title"
        :style="fill ? undefined : { height }"
        :class="{ 'flex-1': fill }"
        class="code-scroll m-0 min-h-0 min-w-0 overflow-y-auto whitespace-pre-wrap break-all p-3 font-mono text-xs leading-relaxed text-zinc-800 outline-none"
    ><span
        v-for="(token, index) in tokens"
        :key="index"
        :class="token.className"
    >{{ token.text }}</span></pre>
  </div>
</template>

<style scoped>
/* Syntax Highlighting */

.hl-property {
  color: #9333ea;
}

.hl-string {
  color: #15803d;
}

.hl-number {
  color: #2563eb;
}

.hl-literal {
  color: #d97706;
}

.hl-punctuation {
  color: #52525b;
}

/* Scrollbar */

.code-scroll::-webkit-scrollbar {
  width: 4px;
  height: 4px;
}

.code-scroll::-webkit-scrollbar-track {
  background: transparent;
}

.code-scroll::-webkit-scrollbar-thumb {
  background: transparent;
  border-radius: 999px;
}

.code-scroll:hover::-webkit-scrollbar-thumb,
.code-scroll:focus::-webkit-scrollbar-thumb {
  background: #d4d4d8;
}

.code-scroll::-webkit-scrollbar-thumb:hover {
  background: #a1a1aa;
}
</style>