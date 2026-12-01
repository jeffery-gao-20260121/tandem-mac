<script setup lang="ts">
import { hierarchy, treemap, treemapSquarify } from 'd3-hierarchy'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

interface Node {
  label?: string
  value?: number
  children?: Node[]
}

const props = defineProps<{ items: Array<{ label: string; value: number }> }>()

const { n } = useI18n()

const tones = ['bg-ramp-3 text-white', 'bg-ramp-2 text-white', 'bg-ramp-1 text-foreground', 'bg-ramp-1/55 text-foreground', 'bg-ramp-1/30 text-foreground', 'bg-ramp-1/20 text-foreground']

const tiles = computed(() => {
  const root = hierarchy<Node>({ children: props.items })
    .sum((node) => node.value ?? 0)
    .sort((a, b) => (b.value ?? 0) - (a.value ?? 0))
  const total = root.value || 1
  return treemap<Node>().tile(treemapSquarify).size([150, 100]).paddingInner(1.2)(root)
    .leaves()
    .map((leaf, index) => ({
      label: leaf.data.label ?? '',
      share: (leaf.value ?? 0) / total,
      tone: tones[index],
      wide: (leaf.x1 - leaf.x0) / 1.5 >= 18,
      style: { left: `${leaf.x0 / 1.5}%`, top: `${leaf.y0}%`, width: `${(leaf.x1 - leaf.x0) / 1.5}%`, height: `${leaf.y1 - leaf.y0}%` },
    }))
})
</script>

<template>
  <div class="space-y-2.5">
    <div class="relative aspect-[3/2] w-full" role="img" :aria-label="tiles.map((tile) => `${tile.label} ${n(tile.share, 'percent')}`).join(', ')">
      <div
        v-for="tile in tiles"
        :key="tile.label"
        class="absolute flex flex-col justify-between gap-1 rounded-md p-2.5"
        :class="tile.tone"
        :style="tile.style"
        :title="`${tile.label} ${n(tile.share, 'percent')}`"
      >
        <span class="truncate text-xs font-medium">{{ tile.wide ? tile.label : '' }}</span>
        <span class="text-sm font-semibold tabular-nums">{{ n(tile.share, 'percent') }}</span>
      </div>
    </div>
    <ul v-if="tiles.some((tile) => !tile.wide)" class="flex flex-wrap gap-x-4 gap-y-1 text-xs" aria-hidden="true">
      <li v-for="tile in tiles.filter((item) => !item.wide)" :key="tile.label" class="flex items-center gap-1.5">
        <span class="size-2.5 rounded-[3px]" :class="tile.tone" />
        <span class="text-foreground/80">{{ tile.label }}</span>
        <span class="text-muted-foreground tabular-nums">{{ n(tile.share, 'percent') }}</span>
      </li>
    </ul>
  </div>
</template>
