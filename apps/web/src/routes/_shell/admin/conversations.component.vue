<script setup lang="ts">
import { CalendarDays, Eye, Search } from '@lucide/vue'
import { Board, Choice, Page, Panel, Person, Tag } from '@tandem/components'
import { useOptions } from '@tandem/composables'
import { compact } from '@tandem/i18n'
import { Lookback } from '@tandem/models'
import { Input } from '@tandem/shadcn/components/input'
import { getRouteApi } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

interface Call {
  tool: string
  input: string
  ok: boolean
}

interface Turn {
  talk: 'invoice' | 'tests' | 'policy' | 'login'
  calls: Call[]
}

interface Conversation {
  id: string
  name: string
  color: string
  project: string
  started: Date
  turns: number
  tokens: number
  log: Turn[]
}

const route = getRouteApi('/_shell/admin/conversations')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t, d } = useI18n()

const periods = useOptions('period', Lookback.options)

const conversations: Conversation[] = [
  {
    id: 'a',
    name: 'Lin Xiao',
    color: 'var(--chart-1)',
    project: 'billing-api',
    started: new Date('2026-11-30T14:05'),
    turns: 46,
    tokens: 812000,
    log: [
      {
        talk: 'invoice',
        calls: [
          { tool: 'Read', input: 'src/invoice/calculate.ts', ok: true },
          { tool: 'Edit', input: 'src/invoice/calculate.ts', ok: true },
        ],
      },
      {
        talk: 'tests',
        calls: [
          { tool: 'Bash', input: 'pnpm test invoice', ok: false },
          { tool: 'Bash', input: 'pnpm test invoice -u', ok: true },
        ],
      },
    ],
  },
  {
    id: 'b',
    name: 'Zhao Xue',
    color: 'var(--chart-3)',
    project: 'halo-soc2',
    started: new Date('2026-11-28T11:03'),
    turns: 17,
    tokens: 264000,
    log: [{ talk: 'policy', calls: [{ tool: 'mcp__notion__search', input: 'SOC2 access control', ok: true }] }],
  },
  {
    id: 'c',
    name: 'Song Yu',
    color: 'var(--chart-4)',
    project: 'portal-web',
    started: new Date('2026-11-27T16:40'),
    turns: 22,
    tokens: 318000,
    log: [{ talk: 'login', calls: [{ tool: 'Skill', input: 'frontend-design', ok: true }] }],
  },
]

const visible = computed(() => conversations.filter((item) => `${item.name} ${item.project}`.includes(search.value.query)))
const selected = computed(() => conversations.find((item) => item.id === search.value.session) ?? conversations[0]!)
const meta = (item: Conversation) => [item.project, t('count.turns', item.turns), compact(item.tokens), d(item.started, 'time')].join(' · ')
</script>

<template>
  <Page :title="t('shell.pages.conversations')" :description="t('conversations.description')">
    <template #actions>
      <div class="relative">
        <Search class="absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
        <Input :model-value="search.query" class="h-8 w-44 rounded-md pl-8 text-[13px] shadow-none" :placeholder="t('conversations.search')" :aria-label="t('conversations.search')" @update:model-value="(query) => update({ query: String(query) })" />
      </div>
      <Choice :model-value="search.period" :options="periods" :label="t('term.period')" :icon="CalendarDays" @update:model-value="(period) => update({ period })" />
    </template>

    <section class="flex items-center gap-3 rounded-xl border border-primary/20 bg-primary/4 px-5 py-3">
      <Eye class="size-4 shrink-0 text-primary" aria-hidden="true" />
      <p class="text-muted-foreground">
        {{ t('conversations.audit') }}
      </p>
    </section>

    <Board class="items-start xl:grid-cols-[1fr_2fr]">
      <Panel :title="t('term.sessions')">
        <ul class="-mx-2 space-y-1">
          <li v-for="item in visible" :key="item.id">
            <button
              type="button"
              class="flex w-full flex-col gap-1 rounded-lg px-2 py-2.5 text-left transition-colors outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
              :class="{ 'bg-primary/8 hover:bg-primary/8': item.id === selected.id }"
              :aria-current="item.id === selected.id"
              @click="update({ session: item.id })"
            >
              <Person :name="item.name" :color="item.color" />
              <span class="pl-7 text-xs text-muted-foreground">{{ meta(item) }}</span>
            </button>
          </li>
        </ul>
      </Panel>
      <Panel :title="t('conversations.title', { name: selected.name })">
        <template #actions>
          <span class="text-xs text-muted-foreground">{{ meta(selected) }}</span>
        </template>
        <ol class="space-y-6">
          <li v-for="(turn, index) in selected.log" :key="turn.talk" class="space-y-3">
            <p class="text-xs font-medium text-muted-foreground">
              {{ t('conversations.turn', { n: index + 1 }) }}
            </p>
            <div class="rounded-lg bg-muted/60 px-3.5 py-2.5">
              <p class="mb-1 text-xs text-muted-foreground">
                {{ t('conversations.prompt') }}
              </p>
              <p>{{ t(`sample.talks.${turn.talk}.prompt`) }}</p>
            </div>
            <div class="border-l-2 pl-3.5">
              <p class="mb-1 text-xs text-muted-foreground">
                {{ t('conversations.thinking') }}
              </p>
              <p class="text-muted-foreground">
                {{ t(`sample.talks.${turn.talk}.thinking`) }}
              </p>
            </div>
            <div>
              <p class="mb-1.5 text-xs text-muted-foreground">
                {{ t('conversations.tools') }}
              </p>
              <ul class="space-y-1.5">
                <li v-for="call in turn.calls" :key="`${call.tool} ${call.input}`" class="flex items-center gap-2 rounded-md border px-3 py-1.5">
                  <code class="font-medium">{{ call.tool }}</code>
                  <code class="min-w-0 flex-1 truncate text-xs text-muted-foreground">{{ call.input }}</code>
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
              <p>{{ t(`sample.talks.${turn.talk}.answer`) }}</p>
            </div>
          </li>
        </ol>
      </Panel>
    </Board>
  </Page>
</template>
