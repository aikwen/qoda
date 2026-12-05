<script setup lang="ts">
import {
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
} from 'vue'

import { useRouter } from 'vue-router'

import {
  getCards,
  searchCards,
} from '../api/api'

import CardItem from '../components/CardItem.vue'
import SettingsModal from '../components/SettingsModal.vue'

import RefreshIcon from '../components/icons/RefreshIcon.vue'
import SearchIcon from '../components/icons/SearchIcon.vue'
import SettingsIcon from '../components/icons/SettingsIcon.vue'

const router = useRouter()

const cards = ref<any[]>([])

const searchExpanded = ref(false)
const searchQuery = ref('')
const searchInput = ref<HTMLInputElement | null>(null)

const showSettings = ref(false)

let searchTimer: ReturnType<typeof setTimeout> | null = null

// 根据当前搜索状态重新获取 Home 列表。
const loadCards = async () => {
  const query = searchQuery.value.trim()

  if (!query) {
    cards.value = await getCards() ?? []
    return
  }

  cards.value = await searchCards(query) ?? []
}

const openCard = (cardId: string) => {
  router.push({
    name: 'card',
    params: {
      card: cardId,
    },
  })
}

const openSearch = async () => {
  searchExpanded.value = true

  await nextTick()

  searchInput.value?.focus()
}

const closeSearch = () => {
  searchExpanded.value = false
  searchQuery.value = ''
}

const handleRefresh = async () => {
  await loadCards()
}

const openSettings = () => {
  showSettings.value = true
}

const closeSettings = () => {
  showSettings.value = false
}

const handleSettingsSaved = async () => {
  showSettings.value = false

  // Workspace 可能已经改变，保存后立即重新扫描首页。
  await loadCards()
}

/*
 * 搜索请求经过轻量 debounce，避免输入过程中连续调用后端。
 * 清空 query 时同样通过 loadCards 恢复完整 Card 列表。
 */
watch(
    searchQuery,
    () => {
      if (searchTimer !== null) {
        clearTimeout(searchTimer)
      }

      searchTimer = setTimeout(() => {
        searchTimer = null
        loadCards()
      }, 250)
    },
)

onMounted(() => {
  loadCards()
})

onBeforeUnmount(() => {
  if (searchTimer !== null) {
    clearTimeout(searchTimer)
  }
})
</script>

<template>
  <main
      class="
      flex min-h-screen flex-col
      bg-[#f5f5f6]
      text-neutral-900
    "
  >
    <!-- Header -->
    <header
        class="
        flex h-14 shrink-0
        items-center
        border-b border-neutral-200
        bg-[#fafafa]
        px-4
      "
    >
      <!-- Search -->
      <div
          class="
          relative
          h-8
          transition-[width]
          duration-200
          ease-out
        "
          :class="
          searchExpanded
            ? 'w-64'
            : 'w-8'
        "
      >
        <button
            v-if="!searchExpanded"
            type="button"
            title="搜索"
            class="
            flex size-8 items-center justify-center
            rounded-lg
            text-neutral-600
            transition-colors
            hover:bg-neutral-200/70
            hover:text-neutral-900
          "
            @click="openSearch"
        >
          <SearchIcon class="size-[18px]" />
        </button>

        <input
            v-else
            ref="searchInput"
            v-model="searchQuery"
            type="text"
            placeholder="搜索 Card..."
            class="
            h-8 w-full
            rounded-lg
            border border-neutral-300
            bg-white
            px-3
            text-sm
            text-neutral-800
            outline-none
            transition
            placeholder:text-neutral-400
            focus:border-neutral-400
            focus:ring-2
            focus:ring-black/[0.03]
          "
            @blur="closeSearch"
        />
      </div>

      <div class="flex-1" />

      <div class="flex items-center gap-1">
        <button
            type="button"
            title="刷新"
            class="
            flex size-8 items-center justify-center
            rounded-lg
            text-neutral-600
            transition-colors
            hover:bg-neutral-200/70
            hover:text-neutral-900
          "
            @click="handleRefresh"
        >
          <RefreshIcon class="size-[18px]" />
        </button>

        <button
            type="button"
            title="设置"
            class="
            flex size-8 items-center justify-center
            rounded-lg
            text-neutral-600
            transition-colors
            hover:bg-neutral-200/70
            hover:text-neutral-900
          "
            @click="openSettings"
        >
          <SettingsIcon class="size-[18px]" />
        </button>
      </div>
    </header>

    <!-- Cards -->
    <section
        class="
        flex-1
        overflow-y-auto
        p-7
      "
    >
      <div
          class="
          grid
          grid-cols-2
          gap-4
        "
      >
        <CardItem
            v-for="card in cards"
            :key="card.id"
            :title="card.title"
            :note-count="card.noteCount"
            @click="openCard(card.id)"
        />
      </div>
    </section>

    <SettingsModal
        v-if="showSettings"
        @close="closeSettings"
        @saved="handleSettingsSaved"
    />
  </main>
</template>