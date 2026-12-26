<script setup lang="ts">
import { computed, ref } from 'vue'

import CodeBlock from '../../common/CodeBlock.vue'

type JsonObject = Record<string, unknown>

const token = ref('')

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

// 根据输入推导解码结果及标准声明。
const result = computed(() => {
  if (!token.value.trim()) {
    return {
      status: 'empty',
    } as const
  }

  try {
    const { header, payload } = decodeJwt(token.value)

    const claims = standardClaims
        .filter(claim =>
            Object.prototype.hasOwnProperty.call(payload, claim.name)
        )
        .map(claim => ({
          name: claim.name,
          label: claim.label,
          value: formatClaim(claim.name, payload[claim.name]),
        }))

    return {
      status: 'success',
      header: JSON.stringify(header, null, 2),
      payload: JSON.stringify(payload, null, 2),
      claims,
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
</script>

<template>
  <section
      class="jwt-scroll flex min-h-0 min-w-0 flex-1 flex-col gap-4 overflow-y-auto py-6"
  >
    <!-- JWT Input -->
    <div class="flex shrink-0 flex-col gap-2">
      <span class="text-sm font-medium text-zinc-700">
        JWT
      </span>

      <textarea
          v-model="token"
          aria-label="JWT Token"
          placeholder="Paste your JWT here..."
          spellcheck="false"
          autocomplete="off"
          class="jwt-input h-32 w-full resize-none rounded-lg border border-[#a1a1aa] bg-white p-3 font-mono text-xs leading-relaxed text-zinc-800 outline-none transition-all focus:border-zinc-600 focus:ring-2 focus:ring-zinc-600/10"
      />
    </div>

    <!-- Error -->
    <div
        v-if="result.status === 'error'"
        class="shrink-0 rounded-md bg-red-50 px-3 py-2 text-xs text-red-600"
    >
      {{ result.message }}
    </div>

    <!-- Header / Payload -->
    <div class="mt-3 grid shrink-0 grid-cols-2 gap-4">
      <div class="flex min-w-0 flex-col gap-2">
        <span class="text-sm font-medium text-zinc-700">
          Header
        </span>

        <CodeBlock
            :code="result.status === 'success' ? result.header : ''"
            language="json"
        />
      </div>

      <div class="flex min-w-0 flex-col gap-2">
        <span class="text-sm font-medium text-zinc-700">
          Payload
        </span>

        <CodeBlock
            :code="result.status === 'success' ? result.payload : ''"
            language="json"
        />
      </div>
    </div>

    <!-- Standard Claims -->
    <div
        v-if="result.status === 'success' && result.claims.length"
        class="mt-2 flex shrink-0 flex-col gap-2"
    >
      <span class="text-sm font-medium text-zinc-700">
        标准声明
      </span>

      <dl
          class="grid grid-cols-[120px_minmax(0,1fr)] gap-x-4 gap-y-3 rounded-lg border border-[#a1a1aa] bg-white p-4 text-xs leading-relaxed"
      >
        <template
            v-for="claim in result.claims"
            :key="claim.name"
        >
          <dt class="text-zinc-500">
            <span class="font-mono">{{ claim.name }}</span>
            （{{ claim.label }}）
          </dt>

          <dd
              class="m-0 min-w-0 whitespace-pre-wrap break-all text-zinc-800"
          >
            {{ claim.value }}
          </dd>
        </template>
      </dl>
    </div>

    <!-- Notice -->
    <span class="shrink-0 text-xs text-zinc-400">
      Decoded only. Signature not verified.
    </span>
  </section>
</template>

<style scoped>
/* 隐藏工具页面的滚动条，但保留滚动能力。 */

.jwt-scroll {
  scrollbar-width: none;
}

.jwt-scroll::-webkit-scrollbar {
  display: none;
}

/* JWT 输入框滚动条。 */

.jwt-input::-webkit-scrollbar {
  width: 4px;
  height: 4px;
}

.jwt-input::-webkit-scrollbar-track {
  background: transparent;
}

.jwt-input::-webkit-scrollbar-thumb {
  background: transparent;
  border-radius: 999px;
}

.jwt-input:hover::-webkit-scrollbar-thumb,
.jwt-input:focus::-webkit-scrollbar-thumb {
  background: #d4d4d8;
}

.jwt-input::-webkit-scrollbar-thumb:hover {
  background: #a1a1aa;
}
</style>