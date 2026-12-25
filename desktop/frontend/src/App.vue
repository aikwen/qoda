<script setup lang="ts">
import { ref } from 'vue'

import Reader from './components/reader/Reader.vue'
import BottomBar from './components/bottom-bar/BottomBar.vue'

const currentPath = ref('dev/toolkit.adoc')
const refreshVersion = ref(0)

function selectDocument(path: string) {
  currentPath.value = path
}

function refreshDocument() {
  refreshVersion.value++
}
</script>

<template>
  <div class="flex h-full w-full flex-col overflow-hidden bg-[#e7e8ec] px-2 pt-2 text-zinc-800">
    <Reader
        :path="currentPath"
        :refresh-version="refreshVersion"
    />

    <BottomBar
        :current-path="currentPath"
        @select="selectDocument"
        @refresh="refreshDocument"
    />
  </div>
</template>