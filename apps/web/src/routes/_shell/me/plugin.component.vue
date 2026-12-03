<script setup lang="ts">
import type { Tone } from '@tandem/components'
import type { Token } from '@tandem/models/api'
import type { Component } from 'vue'
import { ChartColumn, ChevronDown, Ellipsis, Image, MessageSquareText, Plug, Plus, TextCursorInput, Trash2 } from '@lucide/vue'
import { Ago, columnHelper, Confirm, DataTable, Page, palette, Panel, Sparkline, Tag, tones } from '@tandem/components'
import { useFormats, usePlaceholder } from '@tandem/composables'
import { status } from '@tandem/queries'
import { useCreateMyDeletionRequest, useGetMyDeletionRequest, useGetMyReport, useRevokeMyToken } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Card } from '@tandem/shadcn/components/card'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@tandem/shadcn/components/collapsible'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@tandem/shadcn/components/dropdown-menu'
import { Skeleton } from '@tandem/shadcn/components/skeleton'
import { computed, h, ref } from 'vue'
import { I18nT, useI18n } from 'vue-i18n'
import { Personal, TokenState } from '../../../components'
import { useDays, useFigures, usePlugin } from '../../../composables'
import { Binding } from './-components'

const { t, n, d } = useI18n()
const formats = useFormats()

const { tokens, isPending, error, config, token, state, old } = usePlugin()
const { data: report } = useGetMyReport({ range: 'week' })
const { mutate: revoke } = useRevokeMyToken()
const { data: deletion, error: missing } = useGetMyDeletionRequest()
const { mutate: request, isPending: requesting } = useCreateMyDeletionRequest()

const { figure } = useFigures(report)
const days = useDays(() => report.value?.range)
const week = computed(() => (report.value?.days ?? []).slice(-7).map((day) => day.turns))
const totals = computed(() => (['turns', 'sessions'] as const).map((name) => ({ name, value: figure(name)?.value ?? 0 })))

const tone: Record<typeof state.value, Tone> = { normal: 'green', stale: 'gray', pending: 'blue', unbound: 'red' }
const dots: Record<typeof state.value, string> = { normal: 'bg-good', stale: 'bg-chart-muted', pending: 'bg-primary', unbound: 'bg-bad' }
const valid = computed(() => (tokens.value ?? []).filter((item) => !item.revoked_at).length)
const rows = computed(() => [...(tokens.value ?? [])].sort((a, b) => Number(!!a.revoked_at) - Number(!!b.revoked_at)))
const placeholder = usePlaceholder({ isPending, error }, () => t('plugin.none'))

const uploads = computed<Array<{ key: 'stats' | 'content' | 'images' | 'chars'; icon: Component; value: string; tone: Tone }>>(() => {
  const value = config.value
  if (!value) return []
  const images = value.content_upload && value.capture_images
  return [
    { key: 'stats', icon: ChartColumn, value: t('plugin.always'), tone: 'blue' },
    { key: 'content', icon: MessageSquareText, value: t(value.content_upload ? 'ui.on' : 'ui.off'), tone: value.content_upload ? 'green' : 'gray' },
    { key: 'images', icon: Image, value: t(images ? 'ui.on' : 'ui.off'), tone: images ? 'green' : 'gray' },
    { key: 'chars', icon: TextCursorInput, value: formats.integer(value.max_chars), tone: 'gray' },
  ]
})

const absent = computed(() => status(missing.value) === 404)
const resolution = computed(() => {
  if (absent.value || !deletion.value) return undefined
  const time = d(new Date(deletion.value.handled_at ?? deletion.value.requested_at), 'time')
  return t(`deletion.${deletion.value.status}`, { time })
})

const binding = ref(false)
const confirming = ref(false)
const prompt = ref({ title: '', detail: '', action: '', run: () => {} })

function ask(next: typeof prompt.value) {
  prompt.value = next
  confirming.value = true
}

const column = columnHelper<Token>()
const columns = column.columns([
  column.accessor('hint', { header: () => t('term.token'), cell: ({ getValue }) => h('code', { class: 'font-medium' }, `…${getValue()}`) }),
  column.display({ id: 'status', header: () => t('term.status'), cell: ({ row }) => h(TokenState, { token: row.original }) }),
  column.accessor('created_at', { header: () => t('term.created'), cell: ({ getValue }) => h(Ago, { moment: getValue() }), meta: { muted: true } }),
  column.accessor('seen_at', {
    header: () => t('term.seen'),
    cell: ({ row }) => (row.original.seen_at ? h(Ago, { moment: row.original.seen_at }) : h('span', { class: 'text-muted-foreground' }, t('token.pending'))),
  }),
  column.display({
    id: 'versions',
    header: () => t('plugin.versions'),
    cell: ({ row }) => {
      const { plugin_version: plugin, client_version: client } = row.original
      if (!plugin && !client) return h('span', { class: 'text-muted-foreground' }, '—')
      return h('span', { class: 'flex flex-col' }, [
        plugin && h('span', { class: 'flex items-center gap-1.5' }, [t('plugin.version', { version: plugin }), !row.original.revoked_at && old(row.original) && h(Tag, { tone: 'orange' }, () => t('plugin.upgrade'))]),
        client && h('span', { class: 'text-xs text-muted-foreground' }, t('plugin.client', { version: client })),
      ])
    },
  }),
  column.display({
    id: 'actions',
    cell: ({ row }) =>
      row.original.revoked_at
        ? null
        : h(Personal, null, {
            default: ({ disabled }: { disabled: boolean }) =>
              h(DropdownMenu, null, () => [
                h(DropdownMenuTrigger, { asChild: true, disabled }, () => h(Button, { 'variant': 'ghost', 'size': 'icon-xs', 'class': 'text-muted-foreground', disabled, 'aria-label': t('plugin.actions') }, () => h(Ellipsis))),
                h(DropdownMenuContent, { align: 'end' }, () =>
                  h(
                    DropdownMenuItem,
                    {
                      variant: 'destructive',
                      onSelect: () => ask({ title: t('plugin.revoke.title', { hint: row.original.hint }), detail: t('plugin.revoke.detail'), action: t('ui.revoke'), run: () => revoke({ id: row.original.id }) }),
                    },
                    () => [h(Trash2), t('ui.revoke')],
                  ),
                ),
              ]),
          }),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.me.plugin')" :description="t('plugin.description')">
    <template v-if="tokens && state !== 'unbound'" #actions>
      <Button variant="outline" size="sm" class="font-normal" @click="binding = true">
        <Plus class="text-muted-foreground" />
        {{ t('plugin.another') }}
      </Button>
    </template>

    <Skeleton v-if="!tokens" class="h-28 rounded-xl bg-foreground/6" />
    <Card v-else class="flex-row flex-wrap items-center justify-between gap-x-10 gap-y-5 px-6 py-5 shadow-none">
      <div class="flex min-w-0 items-start gap-4">
        <span class="grid size-11 shrink-0 place-items-center rounded-xl" :class="tones[tone[state]]" aria-hidden="true">
          <Plug class="size-5" />
        </span>
        <div class="flex min-w-0 flex-col gap-1">
          <p class="flex items-center gap-2 text-base font-semibold">
            <span class="size-2 shrink-0 rounded-full" :class="dots[state]" aria-hidden="true" />
            {{ t(`reporting.${state}`) }}
          </p>
          <p v-if="token?.seen_at" class="text-muted-foreground">
            <I18nT keypath="plugin.seen">
              <template #time>
                <Ago :moment="token.seen_at" />
              </template>
            </I18nT>
            · {{ t('plugin.valid', { n: formats.integer(valid) }, valid) }}
          </p>
          <p v-else class="text-muted-foreground">
            {{ t(`plugin.hints.${state}`) }}
          </p>
          <div v-if="token?.plugin_version || token?.client_version" class="mt-1.5 flex flex-wrap items-center gap-1.5">
            <Tag v-if="token.plugin_version">
              {{ t('plugin.version', { version: token.plugin_version }) }}
            </Tag>
            <template v-if="old(token)">
              <Tag tone="orange">
                {{ t('plugin.upgrade') }}
              </Tag>
              <span class="text-xs text-muted-foreground">{{ t('plugin.minimum', { version: config?.min_plugin_version }) }}</span>
            </template>
            <Tag v-if="token.client_version">
              {{ t('plugin.client', { version: token.client_version }) }}
            </Tag>
          </div>
        </div>
      </div>
      <div v-if="week.some(Boolean)" class="flex items-end gap-6">
        <div class="flex flex-col gap-2">
          <span class="text-xs font-medium text-muted-foreground">{{ t('range.week') }}</span>
          <span class="flex gap-6">
            <span v-for="total in totals" :key="total.name" class="flex flex-col gap-1">
              <span class="text-2xl leading-none font-semibold">{{ formats.integer(total.value) }}</span>
              <span class="text-xs text-muted-foreground">{{ t(`figure.${total.name}.label`) }}</span>
            </span>
          </span>
        </div>
        <Sparkline class="w-36" :series="{ key: 'turns', label: t('figure.turns.label'), color: palette[0], mark: 'bar', values: week }" :titles="days" :format="formats.integer" :height="44" />
      </div>
    </Card>

    <Panel v-if="tokens && state === 'unbound'" :title="t('shell.actions.link')" :description="t('plugin.binding')">
      <Binding />
    </Panel>

    <div class="grid items-start gap-4 xl:grid-cols-[minmax(0,1.6fr)_minmax(0,1fr)]">
      <Panel :title="t('plugin.tokens')" :description="t('plugin.devices')" flush>
        <DataTable :columns="columns" :data="rows" :sortable="false">
          <template #empty>
            {{ placeholder }}
          </template>
        </DataTable>
      </Panel>

      <Panel :title="t('plugin.uploads')" :description="t('plugin.scope')" flush>
        <ul class="divide-y">
          <li v-for="item in uploads" :key="item.key" class="flex items-center gap-3 px-5 py-3">
            <span class="grid size-8 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary" aria-hidden="true">
              <component :is="item.icon" class="size-4" />
            </span>
            <span class="flex min-w-0 flex-1 flex-col">
              <span class="font-medium">{{ t(`plugin.items.${item.key}.label`) }}</span>
              <span class="text-xs text-muted-foreground">{{ t(`plugin.items.${item.key}.detail`) }}</span>
            </span>
            <Tag :tone="item.tone" class="tabular-nums">
              {{ item.value }}
            </Tag>
          </li>
        </ul>
        <Collapsible v-if="config" class="border-t px-5 py-3">
          <CollapsibleTrigger as-child>
            <Button variant="link" size="sm" class="group h-auto px-0 font-normal">
              {{ t('plugin.details') }}
              <ChevronDown class="transition-transform group-data-[state=open]:rotate-180" />
            </Button>
          </CollapsibleTrigger>
          <CollapsibleContent class="space-y-2 pt-2 leading-relaxed text-muted-foreground">
            <p>{{ t('plugin.notice') }}</p>
            <p>
              <span class="font-medium text-foreground">{{ t('plugin.items.stats.label') }}</span>
              {{ t('plugin.statistics') }}
            </p>
            <p>
              <span class="font-medium text-foreground">{{ t('plugin.items.content.label') }}</span>
              {{ t(config.capture_images ? 'plugin.conversations' : 'plugin.text', { n: n(config.max_chars, 'integer') }) }}
            </p>
            <p>{{ t('plugin.rights') }}</p>
          </CollapsibleContent>
        </Collapsible>
      </Panel>
    </div>

    <section class="flex flex-col gap-3">
      <h2 class="text-[15px] font-semibold tracking-tight text-bad">
        {{ t('plugin.danger') }}
      </h2>
      <Card class="flex-row flex-wrap items-center gap-x-6 gap-y-3 border-bad/40 px-5 py-4 shadow-none">
        <div class="flex min-w-0 flex-1 basis-72 flex-col gap-1">
          <p class="font-medium">
            {{ t('plugin.erase') }}
          </p>
          <p class="text-muted-foreground">
            {{ t('plugin.eraseDetail') }}
          </p>
          <p v-if="resolution" class="flex flex-wrap items-center gap-2 pt-1 text-xs text-muted-foreground">
            <Tag :tone="deletion?.status === 'pending' ? 'orange' : 'gray'">
              {{ resolution }}
            </Tag>
            <span v-if="deletion?.note">{{ t('deletion.note', { note: deletion.note }) }}</span>
          </p>
        </div>
        <Personal v-slot="{ disabled }">
          <Button
            variant="outline"
            size="sm"
            class="border-bad/40 text-bad hover:bg-bad/5 hover:text-bad"
            :disabled="disabled || requesting || deletion?.status === 'pending' || (!absent && !deletion)"
            @click="ask({ title: t('plugin.confirm.title'), detail: t('plugin.confirm.detail'), action: t('plugin.request'), run: () => request() })"
          >
            {{ t('plugin.request') }}
          </Button>
        </Personal>
      </Card>
    </section>

    <Dialog v-model:open="binding">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{{ t('plugin.another') }}</DialogTitle>
          <DialogDescription>{{ t('plugin.binding') }}</DialogDescription>
        </DialogHeader>
        <Binding />
      </DialogContent>
    </Dialog>

    <Confirm v-model:open="confirming" :title="prompt.title" :description="prompt.detail" :action="prompt.action" @confirm="prompt.run()" />
  </Page>
</template>
