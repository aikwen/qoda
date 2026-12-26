<script setup lang="ts">
import { computed, ref } from 'vue'
import { KeyRound } from 'lucide-vue-next'

import Jwt from './tools/Jwt.vue'

// 工具注册列表，数组顺序即为显示顺序。
const tools = [
  {
    id: 'jwt',
    name: 'JWT',
    icon: KeyRound,
    component: Jwt,
  },
] as const

type ToolId = typeof tools[number]['id']

// 默认选中第一个工具。
const activeToolId = ref<ToolId>(tools[0].id)

const activeTool = computed(() =>
    tools.find(tool => tool.id === activeToolId.value) ?? tools[0]
)
</script>

<template>
  <main
      class="flex min-h-0 flex-1 overflow-hidden rounded-lg bg-white"
  >
    <!-- Tool List -->
    <aside
        class="w-40 shrink-0 overflow-y-auto border-r border-zinc-100 p-2 select-none"
    >
      <nav class="flex flex-col gap-1">
        <button
            v-for="tool in tools"
            :key="tool.id"
            :aria-pressed="activeToolId === tool.id"
            class="flex w-full cursor-pointer items-center gap-2 rounded-md px-3 py-2 text-left text-xs transition-colors"
            :class="activeToolId === tool.id
              ? 'bg-zinc-100 font-medium text-zinc-900'
              : 'text-zinc-600 hover:bg-zinc-50'"
            @click="activeToolId = tool.id"
        >
          <component
              :is="tool.icon"
              :size="16"
              class="shrink-0"
          />

          <span class="truncate">
            {{ tool.name }}
          </span>
        </button>
      </nav>
    </aside>

    <!-- Tool Content -->
    <div class="flex min-h-0 min-w-0 flex-1 justify-center overflow-hidden">
      <div class="flex min-h-0 min-w-0 w-4/5 flex-col">
        <KeepAlive>
          <component
              :is="activeTool.component"
              :key="activeTool.id"
          />
        </KeepAlive>
      </div>
    </div>
  </main>
</template>