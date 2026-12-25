<script setup lang="ts">
import { ref, onMounted } from 'vue'

import Reader from './components/reader/Reader.vue'
import BottomBar from './components/bottom-bar/BottomBar.vue'
import Settings from './components/settings/Settings.vue'


import {
  getSettings,
  setShortcut,
  type SettingsConfig,
} from './api/settings'

const currentPath = ref('dev/toolkit.adoc')
const refreshVersion = ref(0)
const rendering = ref(false)
const settingsOpen = ref(false)

const shortcutSaving = ref(false)
const shortcutError = ref('')

// 修改全局快捷键，成功后更新配置状态。
async function updateShortcut(shortcut: string) {
  if (shortcutSaving.value) return

  shortcutError.value = ''

  if (settings.value.shortcut === shortcut) return

  shortcutSaving.value = true

  try {
    await setShortcut(shortcut)

    settings.value.shortcut = shortcut
  } catch (error) {
    shortcutError.value = String(error)
  } finally {
    shortcutSaving.value = false
  }
}

const settings = ref<SettingsConfig>({
  dataPath: '',
  shortcut: '',
})

// 加载应用配置。
async function loadSettings() {
  try {
    settings.value = await getSettings()
  } catch (error) {
    console.error('Failed to load settings:', error)
  }
}

function selectDocument(path: string) {
  currentPath.value = path
}

function refreshDocument() {
  if (rendering.value) return

  refreshVersion.value++
}

onMounted(loadSettings)
</script>

<template>
  <div class="flex h-full w-full flex-col overflow-hidden bg-[#e7e8ec] px-2 pt-2 text-zinc-800">
    <Reader
        v-model:rendering="rendering"
        :path="currentPath"
        :refresh-version="refreshVersion"
    />

    <BottomBar
        :rendering="rendering"
        :current-path="currentPath"
        @select="selectDocument"
        @refresh="refreshDocument"
        @settings="settingsOpen = true"
    />

    <Settings
        v-if="settingsOpen"
        :data-path="settings.dataPath"
        :shortcut="settings.shortcut"
        :shortcut-saving="shortcutSaving"
        :shortcut-error="shortcutError"
        @close="settingsOpen = false"
        @edit-shortcut="updateShortcut"
    />
  </div>
</template>