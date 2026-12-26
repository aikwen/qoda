<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'

import Reader from './components/reader/Reader.vue'
import BottomBar from './components/bottom-bar/BottomBar.vue'
import Settings from './components/settings/Settings.vue'
import Toolkit from './components/toolkit/Toolkit.vue'
import * as shortcut from './lib/shortcut'

import {
  getSettings,
  setShortcut,
  setDataPath,
  chooseDirectory,
  type SettingsConfig,
} from './api/settings'

const currentPath = ref('')
const refreshVersion = ref(0)
const rendering = ref(false)
const settingsOpen = ref(false)
const mode = ref<'reader' | 'toolkit'>('reader')
const explorerOpen = ref(false)

// 快捷键
const explorerShortcut = { ctrl: true, code: 'KeyN' }
const toolkitShortcut = { ctrl: true, code: 'KeyT' }

const settings = ref<SettingsConfig>({
  dataPath: '',
  shortcut: '',
})

const shortcutSaving = ref(false)
const shortcutError = ref('')

const dataPathSaving = ref(false)
const dataPathError = ref('')

// 加载当前实际生效的配置。
async function loadSettings() {
  try {
    settings.value = await getSettings()
  } catch (error) {
    console.error('Failed to load settings:', error)
  }
}

// 修改全局快捷键。
async function updateShortcut(shortcut: string) {
  if (shortcutSaving.value || dataPathSaving.value) return

  shortcutError.value = ''

  if (settings.value.shortcut === shortcut) return

  shortcutSaving.value = true

  try {
    await setShortcut(shortcut)

    settings.value.shortcut = shortcut
    await loadSettings()
  } catch (error) {
    shortcutError.value = String(error)
  } finally {
    shortcutSaving.value = false
  }
}

// 选择并切换数据目录。
async function updateDataPath() {
  if (dataPathSaving.value || shortcutSaving.value) return

  dataPathError.value = ''
  dataPathSaving.value = true

  try {
    const path = await chooseDirectory()

    // 用户取消目录选择。
    if (!path) return

    if (path === settings.value.dataPath) return

    await setDataPath(path)

    // 清除旧数据目录的阅读状态。
    currentPath.value = ''
    rendering.value = false
    refreshVersion.value = 0

    settings.value.dataPath = path
    await loadSettings()
  } catch (error) {
    dataPathError.value = String(error)
  } finally {
    dataPathSaving.value = false
  }
}

function selectDocument(path: string) {
  currentPath.value = path
}

function refreshDocument() {
  if (!currentPath.value || rendering.value) return

  refreshVersion.value++
}

function toggleExplorer() {
  if (mode.value !== 'reader' || settingsOpen.value) return

  explorerOpen.value = !explorerOpen.value
}

function toggleMode() {
  if (settingsOpen.value) return

  explorerOpen.value = false

  mode.value = mode.value === 'reader'
      ? 'toolkit'
      : 'reader'
}

function openSettings() {
  explorerOpen.value = false
  settingsOpen.value = true
}

onMounted(() => {
  shortcut.register(explorerShortcut, toggleExplorer)
  shortcut.register(toolkitShortcut, toggleMode)

  shortcut.attach(window)

  void loadSettings()
})

onUnmounted(() => {
  shortcut.detach(window)

  shortcut.unregister(explorerShortcut)
  shortcut.unregister(toolkitShortcut)
})
</script>

<template>
  <div class="flex h-full w-full flex-col overflow-hidden bg-[#e7e8ec] px-2 pt-2 text-zinc-800">

    <!-- Reader -->
    <Reader
        v-if="currentPath"
        v-show="mode === 'reader'"
        v-model:rendering="rendering"
        :path="currentPath"
        :refresh-version="refreshVersion"
    />

    <!-- Empty Reader -->
    <main
        v-else
        v-show="mode === 'reader'"
        class="flex min-h-0 flex-1 items-center justify-center rounded-lg bg-white"
    >
      <span class="select-none text-sm text-zinc-400">
        {{
          settings.dataPath
              ? 'Select a document'
              : 'No data directory configured'
        }}
      </span>
    </main>

    <!-- Toolkit -->
    <Toolkit v-show="mode === 'toolkit'" />

    <!-- Bottom Bar -->
    <BottomBar
        :mode="mode"
        :rendering="rendering"
        :current-path="currentPath"
        :explorer-open="explorerOpen"
        @select="selectDocument"
        @refresh="refreshDocument"
        @settings="openSettings"
        @toggle-explorer="toggleExplorer"
        @close-explorer="explorerOpen = false"
        @toggle-mode="toggleMode"
    />

    <!-- Settings -->
    <Settings
        v-if="settingsOpen"
        :data-path="settings.dataPath"
        :shortcut="settings.shortcut"
        :shortcut-saving="shortcutSaving"
        :shortcut-error="shortcutError"
        :data-path-saving="dataPathSaving"
        :data-path-error="dataPathError"
        @close="settingsOpen = false"
        @edit-shortcut="updateShortcut"
        @browse="updateDataPath"
    />
  </div>
</template>