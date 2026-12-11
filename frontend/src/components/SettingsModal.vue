<script setup lang="ts">
import {
  onMounted,
  ref,
} from 'vue'

import {
  getConfig,
  selectWorkspace,
  updateConfig,
  updateShortcut,
} from '../api/api'

const emit = defineEmits<{
  close: []
  saved: []
}>()

const defaultShortcut = 'Ctrl+Alt+9'

const workspace = ref('')
const shortcut = ref('')

const recordingShortcut = ref(false)

const loading = ref(false)
const saving = ref(false)
const errorMessage = ref('')

const shortcutDisplay = () => {
  return shortcut.value || defaultShortcut
}

const loadConfig = async () => {
  loading.value = true
  errorMessage.value = ''

  try {
    const config = await getConfig()

    workspace.value = config.workspace ?? ''
    shortcut.value = config.shortcut ?? ''
  } catch (error) {
    errorMessage.value =
        error instanceof Error
            ? error.message
            : String(error)
  } finally {
    loading.value = false
  }
}

const handleSelectWorkspace = async () => {
  errorMessage.value = ''

  try {
    const selected = await selectWorkspace()

    // 用户取消目录选择时保留当前值。
    if (!selected) {
      return
    }

    workspace.value = selected
  } catch (error) {
    errorMessage.value =
        error instanceof Error
            ? error.message
            : String(error)
  }
}

const startShortcutRecording = () => {
  recordingShortcut.value = true
}

const handleShortcutKeydown = (
    event: KeyboardEvent,
) => {
  if (!recordingShortcut.value) {
    return
  }

  event.preventDefault()
  event.stopPropagation()

  // Escape 取消本次录制。
  if (event.key === 'Escape') {
    recordingShortcut.value = false
    return
  }

  // 单独按 modifier 时继续等待主键。
  if (
      event.key === 'Control' ||
      event.key === 'Alt' ||
      event.key === 'Shift' ||
      event.key === 'Meta'
  ) {
    return
  }

  const modifiers: string[] = []

  if (event.ctrlKey) {
    modifiers.push('Ctrl')
  }

  if (event.altKey) {
    modifiers.push('Alt')
  }

  if (event.shiftKey) {
    modifiers.push('Shift')
  }

  if (event.metaKey) {
    modifiers.push('Super')
  }

  // 全局快捷键至少要求一个修饰键。
  if (modifiers.length === 0) {
    errorMessage.value =
        '快捷键至少需要包含 Ctrl、Alt、Shift 或 Win。'
    return
  }

  let key = event.key

  if (key === ' ') {
    key = 'Space'
  } else if (key.length === 1) {
    key = key.toUpperCase()
  }

  shortcut.value = [
    ...modifiers,
    key,
  ].join('+')

  recordingShortcut.value = false
  errorMessage.value = ''
}

const resetShortcut = () => {
  shortcut.value = ''
  recordingShortcut.value = false
  errorMessage.value = ''
}

const handleSave = async () => {
  saving.value = true
  errorMessage.value = ''

  try {
    await updateConfig(
        'workspace',
        workspace.value.trim(),
    )

    await updateShortcut(
        shortcut.value,
    )

    emit('saved')
  } catch (error) {
    errorMessage.value =
        error instanceof Error
            ? error.message
            : String(error)
  } finally {
    saving.value = false
  }
}

const handleClose = () => {
  if (saving.value) {
    return
  }

  emit('close')
}

onMounted(() => {
  loadConfig()
})
</script>

<template>
  <div
      class="
      fixed inset-0 z-50
      flex items-center justify-center
      bg-black/20
      p-6
      backdrop-blur-[1px]
    "
      @mousedown.self="handleClose"
  >
    <section
        class="
        flex
        max-h-[78vh]
        w-full max-w-xl
        flex-col
        overflow-hidden
        rounded-2xl
        border border-neutral-200
        bg-white
        shadow-[0_24px_80px_rgba(0,0,0,0.16)]
      "
    >
      <!-- Header -->
      <header
          class="
          flex h-14 shrink-0
          items-center
          border-b border-neutral-200
          px-5
        "
      >
        <h2
            class="
            text-[16px]
            font-semibold
            tracking-tight
            text-neutral-900
          "
        >
          设置
        </h2>
      </header>

      <!-- Settings -->
      <div
          class="
          min-h-0 flex-1
          overflow-y-auto
          px-5 py-5
        "
      >
        <div
            v-if="loading"
            class="
            py-10
            text-center
            text-sm
            text-neutral-400
          "
        >
          加载中...
        </div>

        <div
            v-else
            class="space-y-7"
        >
          <!-- Workspace -->
          <section>
            <div class="mb-3">
              <h3
                  class="
                  text-sm
                  font-medium
                  text-neutral-900
                "
              >
                笔记目录
              </h3>

              <p
                  class="
                  mt-1
                  text-xs
                  leading-5
                  text-neutral-500
                "
              >
                Qoda 会扫描该目录下的 Card 和 Note。
              </p>
            </div>

            <div
                class="
                flex
                items-center
                gap-2
              "
            >
              <input
                  v-model="workspace"
                  type="text"
                  spellcheck="false"
                  placeholder="选择或输入笔记目录"
                  class="
                  h-9 min-w-0 flex-1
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
              />

              <button
                  type="button"
                  class="
                  h-9 shrink-0
                  rounded-lg
                  border border-neutral-300
                  bg-white
                  px-3
                  text-sm
                  font-medium
                  text-neutral-700
                  transition-colors
                  hover:bg-neutral-50
                  disabled:cursor-not-allowed
                  disabled:opacity-50
                "
                  :disabled="saving"
                  @click="handleSelectWorkspace"
              >
                选择
              </button>
            </div>
          </section>

          <!-- Global Shortcut -->
          <section>
            <div class="mb-3">
              <h3
                  class="
                  text-sm
                  font-medium
                  text-neutral-900
                "
              >
                全局快捷键
              </h3>

              <p
                  class="
                  mt-1
                  text-xs
                  leading-5
                  text-neutral-500
                "
              >
                用于快速显示或隐藏 Qoda。
              </p>
            </div>

            <div
                class="
                flex
                items-center
                gap-2
              "
            >
              <button
                  type="button"
                  class="
                  flex h-9 min-w-0 flex-1
                  items-center
                  rounded-lg
                  border border-neutral-300
                  bg-white
                  px-3
                  text-left
                  text-sm
                  text-neutral-800
                  outline-none
                  transition
                  hover:bg-neutral-50
                  focus:border-neutral-400
                  focus:ring-2
                  focus:ring-black/[0.03]
                "
                  :class="
                  recordingShortcut
                    ? 'border-neutral-400 ring-2 ring-black/[0.03]'
                    : ''
                "
                  :disabled="saving"
                  @click="startShortcutRecording"
                  @keydown="handleShortcutKeydown"
              >
                <span
                    v-if="recordingShortcut"
                    class="text-neutral-400"
                >
                  请按下快捷键...
                </span>

                <span v-else>
                  {{ shortcutDisplay() }}
                </span>
              </button>

              <button
                  type="button"
                  class="
                  h-9 shrink-0
                  rounded-lg
                  px-3
                  text-sm
                  text-neutral-500
                  transition-colors
                  hover:bg-neutral-100
                  hover:text-neutral-800
                  disabled:cursor-not-allowed
                  disabled:opacity-50
                "
                  :disabled="
                  saving ||
                  shortcut === ''
                "
                  @click="resetShortcut"
              >
                恢复默认
              </button>
            </div>

            <p
                v-if="shortcut === ''"
                class="
                mt-2
                text-xs
                text-neutral-400
              "
            >
              当前使用默认快捷键 Ctrl+Alt+9。
            </p>
          </section>
        </div>
      </div>

      <!-- Footer -->
      <footer
          class="
          shrink-0
          border-t border-neutral-200
          bg-[#fafafa]
          px-5 py-3
        "
      >
        <div
            v-if="errorMessage"
            class="
            mb-3
            rounded-lg
            border border-red-200
            bg-red-50
            px-3 py-2
            text-xs
            leading-5
            text-red-700
          "
        >
          {{ errorMessage }}
        </div>

        <div
            class="
            flex
            items-center
            justify-end
            gap-2
          "
        >
          <button
              type="button"
              class="
              h-8
              rounded-lg
              px-3
              text-sm
              text-neutral-600
              transition-colors
              hover:bg-neutral-200/70
              hover:text-neutral-900
              disabled:cursor-not-allowed
              disabled:opacity-50
            "
              :disabled="saving"
              @click="handleClose"
          >
            取消
          </button>

          <button
              type="button"
              class="
              h-8
              rounded-lg
              bg-neutral-900
              px-4
              text-sm
              font-medium
              text-white
              transition-colors
              hover:bg-neutral-800
              disabled:cursor-not-allowed
              disabled:opacity-50
            "
              :disabled="loading || saving"
              @click="handleSave"
          >
            {{ saving ? '保存中...' : '保存' }}
          </button>
        </div>
      </footer>
    </section>
  </div>
</template>