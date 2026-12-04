<script setup lang="ts">
import type { Turn } from '@tandem/models/api'
import { ChevronRight, Wrench } from '@lucide/vue'
import { Panel } from '@tandem/components'
import { compact } from '@tandem/i18n'
import { Badge } from '@tandem/shadcn/components/badge'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@tandem/shadcn/components/collapsible'
import { useI18n } from 'vue-i18n'
import Thinking from './Thinking.vue'

defineProps<{ session: string; turn: Turn }>()

const { t, d } = useI18n()

const tones = { done: 'green', interrupted: 'gray', failed: 'red' } as const
const parts = ['input', 'output'] as const
</script>

<template>
  <Panel :title="t('conversations.turn', { n: turn.turn })" class="scroll-mt-4" lazy>
    <template #actions>
      <Badge :variant="tones[turn.state]">{{ t(`outcome.${turn.state}`) }}</Badge>
      <span class="text-xs text-muted-foreground">{{ d(new Date(turn.started_at), 'time') }} · {{ t('count.tokens', { n: compact(turn.tokens) }, turn.tokens) }}</span>
    </template>
    <div class="ml-auto w-fit max-w-[85%] rounded-2xl bg-primary/8 px-4 py-3">
      <p class="mb-1 text-xs text-muted-foreground">{{ t('conversations.user') }} · {{ d(new Date(turn.started_at), 'clock') }}</p>
      <p class="wrap-break-word whitespace-pre-wrap">{{ turn.prompt }}</p>
    </div>
    <Thinking :session="session" :turn="turn.turn" />
    <Collapsible v-for="(call, index) in turn.calls" :key="index" class="rounded-lg border">
      <CollapsibleTrigger class="group flex w-full items-center gap-2 px-3 py-2 text-left text-sm">
        <ChevronRight class="size-3.5 shrink-0 transition-transform group-data-[state=open]:rotate-90" aria-hidden="true" />
        <Wrench class="size-3.5 shrink-0 text-orange-500" aria-hidden="true" />
        <code class="font-medium">{{ call.tool }}</code>
        <code class="min-w-0 flex-1 truncate text-xs text-muted-foreground">{{ call.summary }}</code>
        <Badge v-if="!call.ok" variant="red">{{ t('conversations.failed') }}</Badge>
        <span class="shrink-0 text-xs text-muted-foreground">{{ d(new Date(call.started_at), 'clock') }}</span>
      </CollapsibleTrigger>
      <CollapsibleContent class="grid gap-3 border-t p-3">
        <div v-for="part in parts" :key="part">
          <p class="mb-1 text-xs text-muted-foreground">{{ t(`conversations.${part}`) }}</p>
          <pre class="max-h-80 overflow-auto rounded-md bg-muted/60 p-3 text-xs break-all whitespace-pre-wrap">{{ call[part] || '—' }}</pre>
        </div>
      </CollapsibleContent>
    </Collapsible>
    <div class="w-fit max-w-[85%] rounded-2xl bg-muted/60 px-4 py-3">
      <p class="mb-1 text-xs text-muted-foreground">{{ t('conversations.assistant') }} · {{ d(new Date(turn.ended_at), 'clock') }}</p>
      <p class="wrap-break-word whitespace-pre-wrap">{{ turn.answer }}</p>
    </div>
  </Panel>
</template>
