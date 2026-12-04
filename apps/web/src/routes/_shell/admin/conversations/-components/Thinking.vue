<script setup lang="ts">
import { ChevronRight } from '@lucide/vue'
import { usePlaceholder } from '@tandem/composables'
import { useGetThinking } from '@tandem/queries/api'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@tandem/shadcn/components/collapsible'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ session: string; turn: number }>()

const { t } = useI18n()

const open = ref(false)

const { data: thoughts, isPending, error } = useGetThinking(() => encodeURIComponent(props.session), () => props.turn, {
  query: { enabled: open, staleTime: Number.POSITIVE_INFINITY },
})

const placeholder = usePlaceholder({ isPending, error }, () => t('conversations.blank'))
</script>

<template>
  <Collapsible v-model:open="open" class="border-l-2 pl-3.5">
    <CollapsibleTrigger class="flex items-center gap-1 text-xs text-muted-foreground hover:text-foreground">
      <ChevronRight class="size-3.5 transition-transform" :class="{ 'rotate-90': open }" aria-hidden="true" />
      {{ t('conversations.thinking') }}
    </CollapsibleTrigger>
    <CollapsibleContent class="mt-1.5 space-y-2">
      <template v-if="thoughts?.length">
        <p v-for="(thought, index) in thoughts" :key="index" class="whitespace-pre-wrap text-muted-foreground">{{ thought }}</p>
      </template>
      <p v-else class="text-muted-foreground">
        {{ placeholder }}
      </p>
    </CollapsibleContent>
  </Collapsible>
</template>
