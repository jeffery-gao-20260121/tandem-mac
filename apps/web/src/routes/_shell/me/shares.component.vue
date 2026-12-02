<script setup lang="ts">
import { Board, Page, Panel, Person, Tag } from '@tandem/components'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

interface Share {
  id: string
  name: string
  from: Date
  to: Date
  time: Date
  color: string
}

const route = getRouteApi('/_shell/me/shares')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t, d } = useI18n()

const shares: Share[] = [
  { id: 'a', name: 'Lin Xiao', from: new Date('2026-11-24T00:00'), to: new Date('2026-11-30T00:00'), time: new Date('2026-11-28T17:40'), color: 'var(--chart-1)' },
  { id: 'b', name: 'Wang Lei', from: new Date('2026-11-24T00:00'), to: new Date('2026-11-30T00:00'), time: new Date('2026-11-28T18:05'), color: 'var(--chart-2)' },
  { id: 'c', name: 'Zhao Xue', from: new Date('2026-11-17T00:00'), to: new Date('2026-11-23T00:00'), time: new Date('2026-11-21T17:12'), color: 'var(--chart-3)' },
  { id: 'd', name: 'Liu Yang', from: new Date('2026-11-17T00:00'), to: new Date('2026-11-23T00:00'), time: new Date('2026-11-21T16:48'), color: 'var(--chart-4)' },
]

const selected = computed(() => shares.find((share) => share.id === search.value.share) ?? shares[0]!)
const opened = ref(new Set(['c', 'd']))
const unread = computed(() => shares.filter((share) => !opened.value.has(share.id)).length)

function open(share: Share) {
  update({ share: share.id })
  opened.value.add(share.id)
}

const content = computed(() => [
  { title: t('shares.item', { title: t('sample.sessions.invoice'), project: 'billing-api' }), lines: [t('shares.done'), t('shares.used', { tools: 'code-review, github', turns: t('count.turns', 46) })] },
  { title: t('shares.item', { title: t('sample.sessions.fields'), project: 'tandem' }), lines: [t('shares.closing'), t('shares.used', { tools: 'test-writer', turns: t('count.turns', 31) })] },
  { title: t('shares.item', { title: t('sample.sessions.login'), project: 'portal-web' }), lines: [t('shares.planned'), t('shares.used', { tools: 'frontend-design, notion', turns: t('count.turns', 22) })] },
])
</script>

<template>
  <Page :title="t('shell.pages.shares')" :description="t('shares.description')">
    <template #actions>
      <Tag v-if="unread" tone="blue">
        {{ t('shares.unread', unread) }}
      </Tag>
    </template>

    <Board class="items-start xl:grid-cols-[1fr_1.5fr]">
      <Panel :title="t('shares.inbox')">
        <ul class="-mx-2 space-y-1">
          <li v-for="share in shares" :key="share.id">
            <button
              type="button"
              class="flex w-full items-center justify-between gap-3 rounded-lg px-2 py-2.5 text-left transition-colors outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
              :class="{ 'bg-primary/8 hover:bg-primary/8': share.id === selected.id }"
              :aria-current="share.id === selected.id"
              @click="open(share)"
            >
              <span class="flex min-w-0 flex-col gap-1">
                <Person :name="share.name" :color="share.color" />
                <span class="pl-7 text-xs text-muted-foreground">{{ t('shares.week', { date: d(share.from, 'day') }) }} · {{ d(share.time, 'time') }}</span>
              </span>
              <Tag :tone="opened.has(share.id) ? 'gray' : 'blue'" :dot="!opened.has(share.id)">
                {{ opened.has(share.id) ? t('shares.read') : t('shares.new') }}
              </Tag>
            </button>
          </li>
        </ul>
      </Panel>
      <Panel :title="t('shares.author', { name: selected.name })">
        <template #actions>
          <span class="text-xs text-muted-foreground">{{ t('shares.meta', { from: d(selected.from, 'day'), to: d(selected.to, 'day'), time: d(selected.time, 'time') }) }}</span>
        </template>
        <article class="space-y-5 leading-relaxed">
          <p>{{ t('shares.intro') }}</p>
          <section v-for="(item, index) in content" :key="item.title" class="flex gap-3">
            <span class="grid size-5 shrink-0 place-items-center rounded-full bg-primary/10 text-xs font-semibold text-primary">{{ index + 1 }}</span>
            <div>
              <p class="font-semibold">
                {{ item.title }}
              </p>
              <p v-for="line in item.lines" :key="line" class="text-muted-foreground">
                {{ line }}
              </p>
            </div>
          </section>
          <p>{{ t('shares.plan') }}</p>
        </article>
      </Panel>
    </Board>
  </Page>
</template>
