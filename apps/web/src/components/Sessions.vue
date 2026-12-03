<script setup lang="ts">
import type { GetMyReportParams } from '@tandem/models/api'
import { Folder } from '@lucide/vue'
import { midnight } from '@tandem/common'
import { Pager, pageSize, Panel } from '@tandem/components'
import { useFormats, usePlaceholder } from '@tandem/composables'
import { useListMySessions, useListOrgMemberSessions } from '@tandem/queries/api'
import { keepPreviousData } from '@tanstack/vue-query'
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

const props = withDefaults(defineProps<{ range: NonNullable<GetMyReportParams['range']>; email?: string; scope?: string }>(), { email: undefined, scope: undefined })

const { t, d } = useI18n()
const formats = useFormats()

const page = ref(1)
const options = { query: { placeholderData: keepPreviousData } }

const { data, isPending, error } = props.email === undefined
  ? useListMySessions(() => ({ range: props.range, page: page.value }), options)
  : useListOrgMemberSessions(() => encodeURIComponent(props.email ?? ''), () => ({ scope: props.scope, range: props.range, page: page.value }), options)

const placeholder = usePlaceholder({ isPending, error }, () => t('report.quiet'))
const turns = (value: number) => t('count.turns', { n: formats.integer(value) }, value)

watch(() => props.range, () => (page.value = 1))
</script>

<template>
  <Panel :title="t('report.sessions')" :description="t('report.journal')" flush>
    <template v-if="data?.days.length">
      <section v-for="day in data.days" :key="day.date" class="border-t first:border-t-0">
        <h3 class="flex items-center justify-between gap-4 bg-muted/50 px-5 py-2 text-xs">
          <span class="font-medium text-foreground/80">{{ d(midnight(day.date), 'day') }} {{ d(midnight(day.date), 'weekday') }}</span>
          <span class="text-muted-foreground tabular-nums">{{ t('count.sessions', { n: formats.integer(day.sessions) }, day.sessions) }} · {{ turns(day.turns) }}</span>
        </h3>
        <ul class="divide-y border-t">
          <li v-for="item in day.items" :key="item.session" class="flex items-center gap-3 px-5 py-3">
            <span class="grid size-8 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary" aria-hidden="true">
              <Folder class="size-4" />
            </span>
            <div class="min-w-0 flex-1">
              <p class="truncate font-medium">
                {{ item.folder ?? t('report.unfiled') }}
              </p>
              <p class="text-xs whitespace-nowrap text-muted-foreground tabular-nums">
                {{ d(new Date(item.started_at), 'clock') }}
              </p>
            </div>
            <div class="shrink-0 text-right">
              <p class="font-medium tabular-nums">
                {{ turns(item.turns) }}
              </p>
              <p class="text-xs whitespace-nowrap text-muted-foreground tabular-nums">
                {{ t('count.tokens', { n: formats.tokens(item.tokens) }, item.tokens) }} · {{ t('report.cost', { value: formats.currency(item.cost) }) }}
              </p>
            </div>
          </li>
        </ul>
      </section>
      <Pager v-model:page="page" class="border-t" :total="data.total" :size="pageSize" />
    </template>
    <p v-else class="px-5 py-8 text-center text-muted-foreground">
      {{ placeholder }}
    </p>
  </Panel>
</template>
