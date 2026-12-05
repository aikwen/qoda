<script setup lang="ts">
type HeadingItem = {
  id: string
  text: string
  level: number
}

const props = withDefaults(
    defineProps<{
      headings?: HeadingItem[]
      activeId?: string
    }>(),
    {
      headings: () => [],
      activeId: '',
    },
)

const emit = defineEmits<{
  select: [id: string]
}>()

const handleSelect = (id: string) => {
  emit('select', id)
}

const getIndentClass = (level: number) => {
  if (level <= 2) {
    return ''
  }

  if (level === 3) {
    return 'pl-4'
  }

  if (level === 4) {
    return 'pl-7'
  }

  return 'pl-10'
}
</script>

<template>
  <nav
      class="
      w-52
      rounded-xl
      border border-neutral-200
      bg-white
      p-3
      shadow-[0_14px_40px_rgba(0,0,0,0.12)]
    "
  >
    <div
        class="
        mb-2
        px-2
        text-xs
        font-semibold
        text-neutral-500
      "
    >
      本页目录
    </div>

    <div
        v-if="props.headings.length"
        class="
           max-h-[60vh]
           overflow-y-auto
           space-y-0.5
           pr-1
        "
    >
      <button
          v-for="heading in props.headings"
          :key="heading.id"
          type="button"
          :title="heading.text"
          class="
          block w-full
          truncate
          rounded-lg
          px-2.5 py-2
          text-left
          text-sm
          transition-colors
        "
          :class="[
          getIndentClass(heading.level),
          heading.id === props.activeId
            ? 'bg-neutral-200 font-medium text-neutral-900'
            : 'text-neutral-600 hover:bg-neutral-100 hover:text-neutral-900',
        ]"
          @click="handleSelect(heading.id)"
      >
        {{ heading.text }}
      </button>
    </div>

    <div
        v-else
        class="
        px-2 py-2
        text-sm
        text-neutral-400
      "
    >
      暂无目录
    </div>
  </nav>
</template>