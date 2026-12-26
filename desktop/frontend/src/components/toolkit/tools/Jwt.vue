<script setup lang="ts">
import { computed, ref } from 'vue'
import { ClipboardPaste, Trash2, Info } from 'lucide-vue-next'

import CodeBlock from '../../common/CodeBlock.vue'

type JsonObject = Record<string, unknown>

const token = ref('')
const pasteError = ref('')

// JWT 标准声明及中文名称。
const standardClaims = [
  { name: 'iat', label: '签发时间' },
  { name: 'exp', label: '过期时间' },
  { name: 'nbf', label: '生效时间' },
  { name: 'iss', label: '签发者' },
  { name: 'aud', label: '受众' },
  { name: 'sub', label: '主体' },
  { name: 'jti', label: '唯一标识' },
] as const

// 从剪贴板读取 JWT。
async function paste() {
  pasteError.value = ''

  try {
    token.value = await navigator.clipboard.readText()
  } catch {
    pasteError.value = 'Unable to read clipboard. Please paste manually.'
  }
}

// 清空输入。
function clear() {
  token.value = ''
  pasteError.value = ''
}

// 解码 Base64URL JSON。
function decodeJson(value: string): JsonObject {
  if (!/^[A-Za-z0-9_-]+$/.test(value)) {
    throw new Error('Invalid Base64URL encoding')
  }

  const base64 = value
      .replace(/-/g, '+')
      .replace(/_/g, '/')

  const padded = base64.padEnd(
      Math.ceil(base64.length / 4) * 4,
      '=',
  )

  const binary = atob(padded)

  const bytes = Uint8Array.from(
      binary,
      char => char.charCodeAt(0),
  )

  const text = new TextDecoder('utf-8', {
    fatal: true,
  }).decode(bytes)

  const result = JSON.parse(text)

  if (
      !result ||
      typeof result !== 'object' ||
      Array.isArray(result)
  ) {
    throw new Error('Expected a JSON object')
  }

  return result
}

// 解析 JWT，不验证签名。
function decodeJwt(value: string) {
  const parts = value
      .trim()
      .replace(/^Bearer\s+/i, '')
      .split('.')

  if (parts.length !== 3 || !parts[0] || !parts[1]) {
    throw new Error('Invalid JWT structure')
  }

  return {
    header: decodeJson(parts[0]),
    payload: decodeJson(parts[1]),
  }
}

// 格式化标准声明。
function formatClaim(name: string, value: unknown): string {
  // NumericDate 时间戳。
  if (
      ['iat', 'exp', 'nbf'].includes(name) &&
      typeof value === 'number' &&
      Number.isFinite(value)
  ) {
    const date = new Date(value * 1000)

    if (!Number.isNaN(date.getTime())) {
      return date.toLocaleString('zh-CN', {
        hour12: false,
      })
    }
  }

  // aud 可能包含多个受众。
  if (
      name === 'aud' &&
      Array.isArray(value) &&
      value.every(item => typeof item === 'string')
  ) {
    return value.join(', ')
  }

  if (typeof value === 'string') {
    return value
  }

  return JSON.stringify(value) ?? String(value)
}

// 根据输入推导解码结果。
const result = computed(() => {
  if (!token.value.trim()) {
    return {
      status: 'empty',
    } as const
  }

  try {
    const { header, payload } = decodeJwt(token.value)

    return {
      status: 'success',
      header: JSON.stringify(header, null, 2),
      payload: JSON.stringify(payload, null, 2),
      claims: payload,
    } as const
  } catch (error) {
    return {
      status: 'error',
      message: error instanceof Error
          ? error.message
          : String(error),
    } as const
  }
})

// 生成标准声明列表，保留缺失的声明。
const claims = computed(() => {
  const payload = result.value.status === 'success'
      ? result.value.claims
      : undefined

  return standardClaims.map(claim => {
    const present = payload !== undefined &&
        Object.prototype.hasOwnProperty.call(payload, claim.name)

    return {
      ...claim,
      present,
      value: present && payload
          ? formatClaim(claim.name, payload[claim.name])
          : '—',
    }
  })
})

// 已存在的标准声明数量。
const claimCount = computed(() =>
    claims.value.filter(claim => claim.present).length
)

// 输入区域错误信息。
const errorMessage = computed(() => {
  if (pasteError.value) {
    return pasteError.value
  }

  return result.value.status === 'error'
      ? result.value.message
      : ''
})
</script>

<template>
  <section
      class="grid min-h-0 min-w-0 flex-1 grid-cols-1 grid-rows-[minmax(0,1fr)_minmax(0,1.8fr)_minmax(0,1.2fr)_auto] gap-4 overflow-hidden px-2 py-4"
  >
    <!-- JWT Input -->
    <div
        class="flex min-h-0 min-w-0 flex-col overflow-hidden rounded-md border border-[#d4d4d8] bg-white shadow-[0_1px_0_rgba(31,35,40,0.04)] transition-shadow focus-within:border-zinc-400 focus-within:ring-2 focus-within:ring-zinc-400/15"
    >
      <!-- Toolbar -->
      <div
          class="flex h-9 shrink-0 select-none items-center justify-between border-b border-[#d4d4d8] bg-[#f6f8fa] px-3"
      >
        <span class="text-xs font-medium text-zinc-700">
          JWT Token
        </span>

        <div class="flex items-center gap-1">
          <button
              type="button"
              title="Paste from clipboard"
              class="flex cursor-pointer items-center gap-1.5 rounded px-2 py-1 text-xs text-zinc-500 transition-colors hover:bg-zinc-200 hover:text-zinc-900"
              @click="paste"
          >
            <ClipboardPaste :size="13" />
            Paste
          </button>

          <div class="mx-1 h-4 w-px bg-zinc-300/60" />

          <button
              type="button"
              title="Clear token"
              :disabled="!token"
              class="flex cursor-pointer items-center gap-1.5 rounded px-2 py-1 text-xs text-zinc-500 transition-colors hover:bg-zinc-200 hover:text-zinc-900 disabled:cursor-default disabled:opacity-30"
              @click="clear"
          >
            <Trash2 :size="13" />
            Clear
          </button>
        </div>
      </div>

      <!-- Input -->
      <textarea
          v-model="token"
          aria-label="JWT Token"
          placeholder="Paste your JWT here..."
          spellcheck="false"
          autocomplete="off"
          class="jwt-scroll min-h-0 w-full flex-1 resize-none overflow-y-auto break-all bg-transparent p-3 font-mono text-xs leading-relaxed text-zinc-800 outline-none placeholder:text-zinc-400"
          @input="pasteError = ''"
      />

      <!-- Error -->
      <div
          v-if="errorMessage"
          role="alert"
          class="shrink-0 bg-red-50 px-3 py-2 text-xs text-red-600"
      >
        {{ errorMessage }}
      </div>
    </div>

    <!-- Header / Payload -->
    <div
        class="grid min-h-0 min-w-0 grid-cols-[minmax(0,1fr)_minmax(0,1fr)] gap-4"
    >
      <CodeBlock
          title="Header"
          :code="result.status === 'success' ? result.header : ''"
          language="json"
          fill
      />

      <CodeBlock
          title="Payload"
          :code="result.status === 'success' ? result.payload : ''"
          language="json"
          fill
      />
    </div>

    <!-- Standard Claims -->
    <div
        class="flex min-h-0 min-w-0 flex-col overflow-hidden rounded-md border border-[#d4d4d8] bg-white shadow-[0_1px_0_rgba(31,35,40,0.04)]"
    >
      <!-- Toolbar -->
      <div
          class="flex h-9 shrink-0 select-none items-center justify-between border-b border-[#d4d4d8] bg-[#f6f8fa] px-3"
      >
        <span class="text-xs font-medium text-zinc-700">
          标准声明
        </span>

        <span class="font-mono text-[10px] tabular-nums text-zinc-400">
          {{ claimCount }} / {{ standardClaims.length }}
        </span>
      </div>

      <!-- Claims Table -->
      <div class="jwt-scroll min-h-0 flex-1 overflow-y-auto">
        <table class="w-full table-fixed border-collapse text-left text-xs">
          <thead class="sticky top-0 bg-white text-zinc-500">
          <tr>
            <th
                class="w-16 border-b border-zinc-200 px-3 py-2 font-normal"
            >
              声明
            </th>

            <th
                class="w-24 border-b border-zinc-200 px-3 py-2 font-normal"
            >
              含义
            </th>

            <th
                class="border-b border-zinc-200 px-3 py-2 font-normal"
            >
              值
            </th>
          </tr>
          </thead>

          <tbody>
          <tr
              v-for="claim in claims"
              :key="claim.name"
              class="border-b border-zinc-100 transition-colors last:border-b-0 hover:bg-[#f6f8fa]"
          >
            <td
                class="px-3 py-2 align-top font-mono font-medium text-zinc-700"
            >
              {{ claim.name }}
            </td>

            <td class="px-3 py-2 align-top text-zinc-500">
              {{ claim.label }}
            </td>

            <td
                class="whitespace-pre-wrap break-all px-3 py-2 align-top"
                :class="claim.present
                    ? 'text-zinc-800'
                    : 'text-zinc-300'"
            >
              {{ claim.value }}
            </td>
          </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Notice -->
    <div
        class="flex shrink-0 select-none items-center gap-1.5 text-xs text-zinc-400"
    >
      <Info :size="13" class="shrink-0" />
      <span>Decoded only. Signature not verified.</span>
    </div>
  </section>
</template>

<style scoped>
/* 内部面板滚动条。 */

.jwt-scroll::-webkit-scrollbar {
  width: 4px;
  height: 4px;
}

.jwt-scroll::-webkit-scrollbar-track {
  background: transparent;
}

.jwt-scroll::-webkit-scrollbar-thumb {
  background: transparent;
  border-radius: 999px;
}

.jwt-scroll:hover::-webkit-scrollbar-thumb,
.jwt-scroll:focus::-webkit-scrollbar-thumb {
  background: #d4d4d8;
}

.jwt-scroll::-webkit-scrollbar-thumb:hover {
  background: #a1a1aa;
}
</style>