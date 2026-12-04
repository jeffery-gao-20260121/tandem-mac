<script setup lang="ts">
import type { Conversation } from '@tandem/models/api'
import { CalendarDays, Eye, MessagesSquare, UserRound } from '@lucide/vue'
import { Board, Choice, ends, Page, palette, Panel, Picker, Strip, Summary } from '@tandem/components'
import { useFormats, usePlaceholder } from '@tandem/composables'
import { compact } from '@tandem/i18n'
import { ListConversationsParams } from '@tandem/models/api'
import { useGetConversation, useListConversationMembers, useListConversations } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@tandem/shadcn/components/empty'
import { getRouteApi } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Thinking } from './-components'
import { counted } from '../../../utils'

const route = getRouteApi('/_shell/admin/conversations')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (previous) => ({ ...previous, ...patch }), replace: true })

const { t, n, d } = useI18n()

const periods = computed(() => ListConversationsParams.shape.days.unwrap().options.map((option) => ({ value: String(option.value), label: t('ui.recent', { n: option.value }, option.value) })))

const { data: reviewable } = useListConversationMembers(() => ({ limit: 200 }))
const { data: conversations, isPending, error } = useListConversations(() => ({ email: search.value.email, days: search.value.days, limit: 200 }), {
  query: { enabled: computed(() => search.value.email !== '') },
})
const sessions = computed(() => conversations.value?.items ?? [])
const { data: transcript } = useGetConversation(() => encodeURIComponent(search.value.session), {
  query: { enabled: computed(() => search.value.session !== ''), staleTime: Number.POSITIVE_INFINITY },
})

const formats = useFormats()
const dates = computed(() =>
  Array.from({ length: search.value.days }, (_, index) => {
    const moment = new Date()
    moment.setHours(0, 0, 0, 0)
    moment.setDate(moment.getDate() - (search.value.days - 1 - index))
    return moment
  }),
)
const perDay = (pick: (item: Conversation) => number) =>
  dates.value.map((start) => {
    const end = start.getTime() + 86_400_000
    return sessions.value.filter((item) => Date.parse(item.started) >= start.getTime() && Date.parse(item.started) < end).reduce((sum, item) => sum + pick(item), 0)
  })
const totals = computed(() => [
  { label: t('term.sessions'), value: formats.integer(sessions.value.length) },
  { label: t('figure.turns.label'), value: formats.integer(sessions.value.reduce((sum, item) => sum + item.turns, 0)) },
  { label: t('figure.tokens.label'), value: formats.tokens(sessions.value.reduce((sum, item) => sum + item.tokens, 0)) },
])
const metrics = computed(() => {
  const list = sessions.value
  const turns = list.reduce((sum, item) => sum + item.turns, 0)
  const tokens = list.reduce((sum, item) => sum + item.tokens, 0)
  const folders = new Map<string, number>()
  for (const item of list) folders.set(item.folder ?? t('report.unfiled'), (folders.get(item.folder ?? t('report.unfiled')) ?? 0) + item.turns)
  const parts = [...folders].sort((a, b) => b[1] - a[1]).map(([label, value], index) => ({ label, value, color: palette[index % palette.length] }))
  const titles = dates.value.map((start) => d(start, 'date'))
  return [
    {
      label: t('term.sessions'),
      value: formats.integer(list.length),
      detail: list.length ? t('conversations.daily') : t('conversations.empty'),
      trend: { series: { key: 'sessions', label: t('term.sessions'), color: palette[0], mark: 'bar' as const, values: perDay(() => 1) }, titles, labels: ends(dates.value.map((start) => d(start, 'week'))), format: formats.integer },
    },
    { label: t('figure.turns.label'), value: formats.integer(turns), parts: counted(parts, formats.integer, t('ui.other')), detail: parts[0] ? t('conversations.folder', { name: parts[0].label }) : t('conversations.empty') },
    {
      label: t('figure.tokens.label'),
      value: formats.tokens(tokens),
      detail: list.length ? t('conversations.average', { n: formats.tokens(Math.round(tokens / list.length)) }) : t('conversations.empty'),
      trend: { series: { key: 'tokens', label: t('figure.tokens.label'), color: palette[1], mark: 'area' as const, values: perDay((item) => item.tokens) }, titles, labels: ends(dates.value.map((start) => d(start, 'week'))), format: formats.tokens },
    },
  ]
})
const subjects = computed(() => (reviewable.value?.items ?? []).map((member) => ({ value: member.email, label: member.name, detail: member.email })))
const placeholder = usePlaceholder({ isPending, error }, () => t('conversations.empty'))
const tones = { done: 'green', interrupted: 'gray', failed: 'red' } as const

const meta = (conversation: Conversation) =>
  [d(new Date(conversation.started), 'time'), t('count.turns', { n: n(conversation.turns, 'integer') }, conversation.turns), t('count.tokens', { n: compact(conversation.tokens) }, conversation.tokens)].join(' · ')
</script>

<template>
  <Page :title="t('shell.pages.admin.conversations')" :description="t('conversations.description')">
    <template #actions>
      <Picker :model-value="search.email" class="w-64" :options="subjects" :label="t('conversations.person')" :icon="UserRound" @update:model-value="(email) => update({ email, session: '' })" />
      <Choice :model-value="String(search.days)" :options="periods" :label="t('term.period')" :icon="CalendarDays" @update:model-value="(days) => update({ days: Number(days) as typeof search.days, session: '' })" />
    </template>

    <section class="flex items-center gap-3 rounded-xl border border-primary/20 bg-primary/4 px-5 py-3">
      <Eye class="size-4 shrink-0 text-primary" aria-hidden="true" />
      <p class="text-muted-foreground">
        {{ t('conversations.audit') }}
      </p>
    </section>

    <Strip v-if="search.email && conversations" :items="metrics" />

    <Empty v-if="!search.email" class="border bg-card">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <UserRound />
        </EmptyMedia>
        <EmptyTitle>{{ t('conversations.choose') }}</EmptyTitle>
        <EmptyDescription>{{ t('conversations.hint') }}</EmptyDescription>
      </EmptyHeader>
    </Empty>

    <Board v-else class="items-stretch xl:grid-cols-[1fr_2fr]">
      <Panel :title="t('term.sessions')">
        <ul v-if="sessions.length" class="-mx-2 max-h-[64svh] space-y-1 overflow-y-auto">
          <li v-for="item in sessions" :key="item.session">
            <button
              type="button"
              class="flex w-full flex-col gap-1 rounded-lg px-2 py-2.5 text-left transition-colors outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
              :class="{ 'bg-primary/8 hover:bg-primary/8': item.session === search.session }"
              :aria-current="item.session === search.session"
              @click="update({ session: item.session })"
            >
              <span class="truncate font-medium">{{ item.folder ?? t('report.unfiled') }}</span>
              <span class="text-xs text-muted-foreground">{{ meta(item) }}</span>
            </button>
          </li>
        </ul>
        <p v-else class="py-6 text-center text-muted-foreground">
          {{ placeholder }}
        </p>
        <template v-if="sessions.length" #footer>
          <Summary :items="totals" />
        </template>
      </Panel>

      <Panel v-if="transcript" :title="t('conversations.title', { name: transcript.name })">
        <template #actions>
          <span class="text-xs text-muted-foreground">{{ transcript.folder ?? t('report.unfiled') }} · {{ t('count.turns', { n: n(transcript.turns.length, 'integer') }, transcript.turns.length) }}</span>
        </template>
        <ol class="max-h-[64svh] space-y-6 overflow-y-auto pr-1">
          <li v-for="turn in transcript.turns" :key="turn.turn" class="space-y-3">
            <p class="flex items-center gap-2 text-xs font-medium text-muted-foreground">
              {{ t('conversations.turn', { n: turn.turn }) }} · {{ d(new Date(turn.started), 'time') }}
              <Badge :variant="tones[turn.state]">
                {{ t(`outcome.${turn.state}`) }}
              </Badge>
            </p>
            <div class="rounded-lg bg-muted/60 px-3.5 py-2.5">
              <p class="mb-1 text-xs text-muted-foreground">
                {{ t('conversations.prompt') }}
              </p>
              <p class="whitespace-pre-wrap">{{ turn.prompt }}</p>
            </div>
            <Thinking :session="transcript.session" :turn="turn.turn" />
            <div v-if="turn.calls.length">
              <p class="mb-1.5 text-xs text-muted-foreground">
                {{ t('conversations.tools') }}
              </p>
              <ul class="space-y-1.5">
                <li v-for="(call, index) in turn.calls" :key="index" class="flex items-center gap-2 rounded-md border px-3 py-1.5">
                  <code class="font-medium">{{ call.tool }}</code>
                  <code class="min-w-0 flex-1 truncate text-xs text-muted-foreground" :title="call.input">{{ call.input }}</code>
                  <Badge v-if="!call.ok" variant="red">
                    {{ t('conversations.failed') }}
                  </Badge>
                </li>
              </ul>
            </div>
            <div>
              <p class="mb-1 text-xs text-muted-foreground">
                {{ t('conversations.answer') }}
              </p>
              <p class="whitespace-pre-wrap">{{ turn.answer }}</p>
            </div>
          </li>
        </ol>
      </Panel>

      <Empty v-else class="border bg-card">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <MessagesSquare />
          </EmptyMedia>
          <EmptyTitle>{{ t('conversations.pick') }}</EmptyTitle>
          <EmptyDescription>{{ t('conversations.audit') }}</EmptyDescription>
        </EmptyHeader>
      </Empty>
    </Board>
  </Page>
</template>
