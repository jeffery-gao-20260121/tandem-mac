<script setup lang="ts">
withDefaults(defineProps<{ tone?: 'gray' | 'orange' | 'blue' | 'green' | 'red'; dot?: boolean }>(), { tone: 'gray', dot: false })

const tones = {
  gray: 'bg-[#f2f3f5] text-[#4b5563]',
  orange: 'bg-[#fff1e6] text-[#c2410c]',
  blue: 'bg-[#eaf0ff] text-[#1d4ed8]',
  green: 'bg-[#e8f6ee] text-[#15803d]',
  red: 'bg-[#fdecec] text-[#c81e1e]',
}
</script>

<template>
  <span class="inline-flex items-center gap-1 whitespace-nowrap rounded-md px-1.5 py-0.5 text-xs font-medium" :class="tones[tone]">
    <span v-if="dot" class="size-1.5 rounded-full bg-current" aria-hidden="true" />
    <slot />
  </span>
</template>
