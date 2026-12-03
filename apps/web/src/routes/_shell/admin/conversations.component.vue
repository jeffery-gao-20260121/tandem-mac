<script setup lang="ts">
import type { Conversation } from '@tandem/models/api'
import { CalendarDays, Eye, MessagesSquare, UserRound } from '@lucide/vue'
import { Board, Choice, Page, Panel, Picker, Tag } from '@tandem/components'
import { useOptions, usePlaceholder } from '@tandem/composables'
import { compact } from '@tandem/i18n'
import { ListConversationsParams } from '@tandem/models/api'
import { useGetConversation, useListConversationMembers, useListConversations } from '@tandem/queries/api'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@tandem/shadcn/components/empty'
import { getRouteApi } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Thinking } from './-components'

const route = getRouteApi('/_shell/admin/conversations')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t, n, d } = useI18n()

const periods = useOptions('period', ListConversationsParams.shape.period.options)

const { data: reviewable } = useListConversationMembers()
const { data: conversations, isPending, error } = useListConversations(() => ({ email: search.value.email, period: search.value.period }), {
  query: { enabled: computed(() => search.value.email !== '') },
})
const { data: transcript } = useGetConversation(() => encodeURIComponent(search.value.session), {
  query: { enabled: computed(() => search.value.session !== ''), staleTime: Number.POSITIVE_INFINITY },
})

const subjects = computed(() => (reviewable.value ?? []).map((member) => ({ value: member.email, label: member.name, detail: member.email })))
const placeholder = usePlaceholder({ isPending, error }, () => t('conversations.empty'))
const tones = { done: 'green', interrupted: 'gray', failed: 'red' } as const

const meta = (conversation: Conversation) =>
  [d(new Date(conversation.started), 'time'), t('count.turns', { n: n(conversation.turns, 'integer') }, conversation.turns), t('count.tokens', { n: compact(conversation.tokens) }, conversation.tokens)].join(' · ')
</script>

<template>
  <Page :title="t('shell.pages.admin.conversations')" :description="t('conversations.description')">
    <template #actions>
      <Picker :model-value="search.email" class="w-64" :options="subjects" :label="t('conversations.person')" :icon="UserRound" @update:model-value="(email) => update({ email, session: '' })" />
      <Choice :model-value="search.period" :options="periods" :label="t('term.period')" :icon="CalendarDays" @update:model-value="(period) => update({ period, session: '' })" />
    </template>

    <section class="flex items-center gap-3 rounded-xl border border-primary/20 bg-primary/4 px-5 py-3">
      <Eye class="size-4 shrink-0 text-primary" aria-hidden="true" />
      <p class="text-muted-foreground">
        {{ t('conversations.audit') }}
      </p>
    </section>

    <Empty v-if="!search.email" class="border bg-card">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <UserRound />
        </EmptyMedia>
        <EmptyTitle>{{ t('conversations.choose') }}</EmptyTitle>
        <EmptyDescription>{{ t('conversations.hint') }}</EmptyDescription>
      </EmptyHeader>
    </Empty>

    <Board v-else class="items-start xl:grid-cols-[1fr_2fr]">
      <Panel :title="t('term.sessions')">
        <ul v-if="conversations?.length" class="-mx-2 space-y-1">
          <li v-for="item in conversations" :key="item.session">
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
      </Panel>

      <Panel v-if="transcript" :title="t('conversations.title', { name: transcript.name })">
        <template #actions>
          <span class="text-xs text-muted-foreground">{{ transcript.folder ?? t('report.unfiled') }} · {{ t('count.turns', { n: n(transcript.turns.length, 'integer') }, transcript.turns.length) }}</span>
        </template>
        <ol class="space-y-6">
          <li v-for="turn in transcript.turns" :key="turn.turn" class="space-y-3">
            <p class="flex items-center gap-2 text-xs font-medium text-muted-foreground">
              {{ t('conversations.turn', { n: turn.turn }) }} · {{ d(new Date(turn.started), 'time') }}
              <Tag :tone="tones[turn.state]">
                {{ t(`outcome.${turn.state}`) }}
              </Tag>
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
                  <Tag v-if="!call.ok" tone="red">
                    {{ t('conversations.failed') }}
                  </Tag>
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
