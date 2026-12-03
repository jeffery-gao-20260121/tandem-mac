<script setup lang="ts">
import type { Change, Trend } from './series'
import { CircleHelp } from '@lucide/vue'
import { Tooltip, TooltipContent, TooltipTrigger } from '@tandem/shadcn/components/tooltip'
import { useI18n } from 'vue-i18n'
import Delta from './Delta.vue'
import Sparkline from './Sparkline.vue'

withDefaults(defineProps<{ label: string; value: string; hint?: string; detail?: string; change?: Change; trend?: Trend }>(), {
  hint: undefined,
  detail: undefined,
  change: undefined,
  trend: undefined,
})

const { t } = useI18n()
</script>

<template>
  <section class="flex min-w-0 flex-col rounded-xl border bg-card px-4 pt-3.5 pb-3">
    <header class="flex min-w-0 items-center gap-1.5 text-foreground/80">
      <h3 class="truncate">
        {{ label }}
      </h3>
      <Tooltip v-if="hint">
        <TooltipTrigger as-child>
          <button type="button" class="shrink-0 rounded-sm text-muted-foreground/70 outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring/50" :aria-label="hint">
            <CircleHelp class="size-3.5" aria-hidden="true" />
          </button>
        </TooltipTrigger>
        <TooltipContent class="max-w-64">
          {{ hint }}
        </TooltipContent>
      </Tooltip>
    </header>
    <p class="mt-2 truncate text-2xl leading-none font-semibold tracking-tight">
      {{ value }}
    </p>
    <p v-if="change" class="mt-2 flex min-w-0 items-center gap-1.5 text-xs">
      <Delta :change="change" />
      <span class="truncate text-muted-foreground">{{ t('ui.compare') }}</span>
    </p>
    <p v-if="detail" class="truncate text-xs text-muted-foreground" :class="change ? 'mt-1' : 'mt-2'" :title="detail">
      {{ detail }}
    </p>
    <Sparkline v-if="trend" v-bind="trend" class="-mx-1 mt-auto pt-2" />
  </section>
</template>
