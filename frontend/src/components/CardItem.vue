<script setup lang="ts">
defineProps({
  /**
   * Card 显示名称。
   *
   * 例如：
   * Kafka
   * Go
   * Database
   */
  title: {
    type: String,
    required: true,
  },

  /**
   * 当前 Card 下的 Note 数量。
   */
  noteCount: {
    type: Number,
    required: true,
  },
})

/**
 * 当用户点击 Card 时触发。
 */
const emit = defineEmits<{
  click: []
}>()

const handleClick = () => {
  emit('click')
}
</script>

<template>
  <button
      type="button"
      :title="title"
      class="
      min-h-36
      rounded-xl
      border border-neutral-200
      bg-white
      p-5

      text-left

      shadow-[0_1px_2px_rgba(0,0,0,0.03)]

      transition

      hover:-translate-y-px
      hover:border-neutral-300
      hover:shadow-[0_8px_24px_rgba(0,0,0,0.06)]

      active:translate-y-0
    "
      @click="handleClick"
  >
    <div
        class="
        flex h-full
        flex-col
        justify-between
      "
    >
      <!-- Card 标题 -->
      <h2
          class="
          truncate
          text-lg
          font-semibold
          tracking-tight
          text-neutral-900
        "
      >
        {{ title }}
      </h2>

      <!-- Note 数量 -->
      <span
          class="
          text-sm
          text-neutral-500
        "
      >
        {{ noteCount }} 篇笔记
      </span>
    </div>
  </button>
</template>