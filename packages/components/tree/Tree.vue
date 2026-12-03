<script setup lang="ts" generic="T extends { children?: T[] }">
import type { HTMLAttributes } from 'vue'
import { ChevronRight } from '@lucide/vue'
import { cn } from 'cn'
import { TreeItem, TreeRoot } from 'reka-ui'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ items: T[]; identify: (item: T) => string; label: string; layout: HTMLAttributes['class'] }>()

const emit = defineEmits<{ open: [item: T] }>()

const { t } = useI18n()

const collapsed = ref(new Set<string>())

const children = (item: T) => (item.children?.length ? item.children : undefined)
const branches = (items: T[]): string[] => items.flatMap((item) => (item.children?.length ? [props.identify(item), ...branches(item.children)] : []))
const expanded = computed({
  get: () => branches(props.items).filter((key) => !collapsed.value.has(key)),
  set: (keys) => (collapsed.value = new Set(branches(props.items).filter((key) => !keys.includes(key)))),
})

const guide = (level: number) => ({ left: `${1.25 + 0.75 + (level - 1) * 1.5}rem` })
</script>

<template>
  <div class="min-w-0 overflow-x-auto bg-card">
    <div :class="cn('grid h-9 min-w-fit items-center bg-muted/60 text-xs text-muted-foreground *:px-3 *:first:pl-5 *:last:pr-5', layout)" aria-hidden="true">
      <slot name="header" />
    </div>
    <TreeRoot v-slot="{ flattenItems }" v-model:expanded="expanded" as="div" :items="items" :get-key="identify" :get-children="children" :aria-label="label">
      <TreeItem
        v-for="node in flattenItems"
        :key="node._id"
        v-slot="{ isExpanded, handleToggle }"
        v-bind="node.bind"
        as="div"
        :class="cn('group grid min-h-12 min-w-fit cursor-pointer items-center border-t outline-none hover:bg-muted/40 focus-visible:bg-muted/50 *:px-3 *:last:pr-5', layout)"
        @select="emit('open', node.value)"
        @toggle="(event) => event.detail.originalEvent.type === 'click' && event.preventDefault()"
      >
        <div class="relative flex min-w-0 items-center gap-1.5 self-stretch" :style="{ paddingLeft: `${1.25 + (node.level - 1) * 1.5}rem` }">
          <span v-for="level in node.level - 1" :key="level" class="absolute inset-y-0 w-px bg-border" :style="guide(level)" aria-hidden="true" />
          <button
            v-if="node.hasChildren"
            type="button"
            tabindex="-1"
            class="-ml-1 grid size-6 shrink-0 place-items-center rounded-md text-muted-foreground outline-none hover:bg-muted hover:text-foreground"
            :aria-label="t(isExpanded ? 'ui.collapse' : 'ui.expand')"
            @click.stop="handleToggle()"
          >
            <ChevronRight class="size-4 transition-transform" :class="{ 'rotate-90': isExpanded }" aria-hidden="true" />
          </button>
          <span v-else class="-ml-1 size-6 shrink-0" aria-hidden="true" />
          <slot name="item" :item="node.value" />
        </div>
        <slot :item="node.value" />
      </TreeItem>
    </TreeRoot>
    <div v-if="!items.length" class="border-t px-5 py-8 text-center text-muted-foreground">
      <slot name="empty" />
    </div>
  </div>
</template>
