<script setup lang="ts">
import { computed, ref, watch, onBeforeUnmount } from 'vue'
import { Copy, Check, CircleAlert } from 'lucide-vue-next'

import { highlightJson } from '../../lib/highlight'

const props = withDefaults(defineProps<{
  code: string
  language?: 'json' | 'text'
  height?: string
}>(), {
  language: 'text',
  height: '192px',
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
      class="relative min-w-0 rounded-lg border border-[#a1a1aa] bg-white"
  >
    <!-- Copy Button -->
    <button
        type="button"
        :title="copyStatus === 'copied'
          ? 'Copied'
          : copyStatus === 'error'
            ? 'Failed to copy'
            : 'Copy'"
        :disabled="!code"
        class="absolute right-2 top-2 z-10 cursor-pointer rounded bg-white p-1 text-zinc-500 transition-colors hover:bg-zinc-100 hover:text-zinc-900 disabled:cursor-default disabled:opacity-30"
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

    <!-- Code -->
    <pre
        tabindex="0"
        aria-label="Code output"
        :style="{ height }"
        class="code-scroll m-0 overflow-y-auto whitespace-pre-wrap break-all rounded-lg p-3 pr-9 font-mono text-xs leading-relaxed text-zinc-800 outline-none"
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