<script setup lang="ts">
import type { Status } from '@tandem/models'
import { ChartColumn, Copy, MessageSquareText, Plug, TriangleAlert } from '@lucide/vue'
import { Board, columnHelper, DataTable, Page, Panel, Tag } from '@tandem/components'
import { useCopy } from '@tandem/composables'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h } from 'vue'
import { useI18n } from 'vue-i18n'
import { Health } from '../../../components'

interface Device {
  hint: string
  created: string
  seen: string
  plugin: string
  client: string
  status: Status
}

const { t, d } = useI18n()
const copy = useCopy()

const code = 'K7QX-2M9P'

const steps = computed(() => [t('plugin.run'), t('plugin.paste'), t('plugin.restart')])

const uploads = computed(() => [
  { title: t('plugin.stats'), detail: t('plugin.statsDetail'), icon: ChartColumn },
  { title: t('plugin.content'), detail: t('plugin.contentDetail', { name: 'Chen Mo' }), icon: MessageSquareText },
])

const devices = computed<Device[]>(() => [
  { hint: '…a3f2', created: d(new Date('2026-10-21T09:00'), 'day'), seen: t('ago.minute', { n: 12 }), plugin: '0.1.1', client: '2.1.284', status: 'active' },
  { hint: '…7c19', created: d(new Date('2026-09-30T09:00'), 'day'), seen: d(new Date('2026-10-21T09:00'), 'day'), plugin: '0.1.0', client: '2.1.266', status: 'revoked' },
])

const column = columnHelper<Device>()
const columns = column.columns([
  column.accessor('hint', { header: () => t('term.token'), cell: ({ getValue }) => h('code', { class: 'font-medium' }, getValue()) }),
  column.accessor('created', { header: () => t('term.created'), meta: { muted: true } }),
  column.accessor('seen', { header: () => t('term.seen') }),
  column.accessor('plugin', { header: () => t('term.version') }),
  column.accessor('client', { header: 'Claude Code' }),
  column.accessor('status', { header: () => t('term.status'), cell: ({ getValue }) => h(Health, { value: getValue() }) }),
  column.display({
    id: 'revoke',
    cell: ({ row }) => (row.original.status === 'revoked' ? null : h(Button, { variant: 'outline', size: 'xs' }, () => t('ui.revoke'))),
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.plugin')" :description="t('plugin.description')">
    <template #actions>
      <Button size="sm">
        <Plug />
        {{ t('plugin.generate') }}
      </Button>
    </template>

    <Board class="items-start xl:grid-cols-[1.3fr_1fr]">
      <Panel :title="t('shell.actions.link')">
        <template #actions>
          <Tag tone="orange">
            {{ t('plugin.expires', { time: '09:42' }) }}
          </Tag>
        </template>
        <ol class="flex flex-wrap gap-x-6 gap-y-2">
          <li v-for="(step, index) in steps" :key="step" class="flex items-center gap-2">
            <span class="grid size-5 place-items-center rounded-full bg-primary/10 text-xs font-semibold text-primary">{{ index + 1 }}</span>
            {{ step }}
          </li>
        </ol>
        <div class="flex items-center gap-2 rounded-lg border bg-muted/60 px-4 py-3">
          <code class="min-w-0 flex-1 font-mono text-2xl font-semibold tracking-[0.2em]">{{ code }}</code>
          <Button variant="ghost" size="icon-xs" :aria-label="t('plugin.copy')" @click="copy(code)">
            <Copy />
          </Button>
        </div>
      </Panel>
      <Panel :title="t('plugin.uploads')">
        <template #actions>
          <Tag tone="green" dot>
            {{ t('plugin.on') }}
          </Tag>
        </template>
        <p>{{ t('plugin.notice') }}</p>
        <ul class="space-y-4">
          <li v-for="item in uploads" :key="item.title" class="flex gap-3">
            <span class="grid size-8 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary" aria-hidden="true">
              <component :is="item.icon" class="size-4" />
            </span>
            <span class="leading-relaxed">
              <span class="block font-semibold">{{ item.title }}</span>
              <span class="text-muted-foreground">{{ item.detail }}</span>
            </span>
          </li>
        </ul>
        <p class="text-muted-foreground">
          {{ t('plugin.rights') }}
        </p>
        <p class="text-muted-foreground">
          {{ t('plugin.contact', { name: 'Chen Mo' }) }}
        </p>
      </Panel>
    </Board>

    <Panel :title="t('plugin.devices')" flush>
      <DataTable :columns="columns" :data="devices" :sortable="false" />
    </Panel>

    <section class="flex flex-wrap items-center gap-4 rounded-xl border border-bad/25 bg-bad/3 p-5">
      <span class="grid size-9 shrink-0 place-items-center rounded-full bg-bad/10 text-bad" aria-hidden="true">
        <TriangleAlert class="size-4" />
      </span>
      <div class="min-w-0 flex-1 space-y-0.5">
        <h2 class="text-[15px] font-semibold">
          {{ t('plugin.erase') }}
        </h2>
        <p class="text-muted-foreground">
          {{ t('plugin.eraseDetail') }}
        </p>
      </div>
      <Tag>{{ t('plugin.none') }}</Tag>
      <Button variant="outline" size="sm" class="border-bad/30 text-bad hover:bg-bad/5 hover:text-bad">
        {{ t('plugin.request') }}
      </Button>
    </section>
  </Page>
</template>
