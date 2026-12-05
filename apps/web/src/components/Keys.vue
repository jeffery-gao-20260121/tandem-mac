<script setup lang="ts">
import type { Key } from '@tandem/models/api'
import { KeyRound } from '@lucide/vue'
import { Badges, columnHelper, Confirm, DataTable } from '@tandem/components'
import { useCollection, usePlaceholder } from '@tandem/composables'
import {
  getListIamKeysQueryKey,
  getListIamKeysUrl,
  getListMyKeysQueryKey,
  getListMyKeysUrl,
  getListSystemKeysQueryKey,
  getListSystemKeysUrl,
  listIamKeys,
  listMyKeys,
  listSystemKeys,
  useListSystemOrganizations,
} from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h, ref, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useGlossary, useIdentity } from '../composables'
import Personal from './Personal.vue'

const props = withDefaults(defineProps<{ level: Key['level']; placeholder: string; permission?: string[]; revocable?: boolean }>(), { permission: undefined, revocable: true })

const emit = defineEmits<{ revoke: [key: Key] }>()

const { t, d } = useI18n()
const { permission } = useGlossary()

const params = () => ({ permission: props.permission })
const sort = [{ id: 'created_at', desc: true }]
const list =
  props.level === 'system'
    ? useCollection({ fetch: listSystemKeys, key: getListSystemKeysQueryKey, url: getListSystemKeysUrl, params, sort })
    : props.level === 'organization'
      ? useCollection({ fetch: listIamKeys, key: getListIamKeysQueryKey, url: getListIamKeysUrl, params, sort })
      : useCollection({ fetch: listMyKeys, key: getListMyKeysQueryKey, url: getListMyKeysUrl, params, sort })
if (props.level !== 'user') list.filters = [{ id: 'issued', value: ['false'] }]
const empty = usePlaceholder({ isPending: toRef(list, 'pending'), error: toRef(list, 'error') }, () => props.placeholder)

const { me } = useIdentity()
const { data: directory } = useListSystemOrganizations({ limit: 200 }, { query: { enabled: props.level === 'system' } })

const names = computed(() => new Map([...(me.value?.organizations ?? []), ...(directory.value?.items ?? [])].map((item) => [item.id, item.name])))
const tones = { system: 'orange', organization: 'blue', user: 'gray' } as const

const confirming = ref(false)
const target = ref<Key>()

function ask(key: Key) {
  target.value = key
  confirming.value = true
}

const owner = (key: Key) => key.email ?? (key.organization ? names.value.get(key.organization) : undefined)

function creator(key: Key) {
  if (key.creator === null) return key.issuer?.name ?? t('keys.application')
  if (key.creator === 'system') return t('keys.cli')
  if (key.creator === 'admin') return t('audit.admin')
  return key.creator === `user:${me.value?.member?.id}` ? t('keys.self') : (key.creator_name ?? key.creator)
}

function expiry(key: Key) {
  if (key.expires_at === null) return h('span', { class: 'text-muted-foreground' }, t('keys.forever'))
  const moment = new Date(key.expires_at)
  return moment <= new Date() ? h(Badge, { variant: 'red', dot: true }, () => t('keys.expired')) : d(moment, 'date')
}

const column = columnHelper<Key>()
const columns = column.columns([
  column.accessor('name', {
    header: () => t('term.name'),
    cell: ({ row }) =>
      h('span', { class: 'flex min-w-0 items-center gap-3' }, [
        h('span', { 'class': 'grid size-9 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary', 'aria-hidden': 'true' }, h(KeyRound, { class: 'size-4' })),
        h('span', { class: 'flex min-w-0 flex-col' }, [h('span', { class: 'truncate font-medium' }, row.original.name), h('span', { class: 'text-xs text-muted-foreground' }, [h('code', `…${row.original.hint}`), h('span', { class: '@4xl/table:hidden' }, ` · ${t('count.permissions', { n: row.original.permissions.length }, row.original.permissions.length)}`)])]),
      ]),
  }),
  ...(props.level === 'user'
    ? []
    : [
        column.accessor('level', {
          header: () => t('keys.owner'),
          cell: ({ row }) =>
            h('span', { class: 'flex items-center gap-2' }, [
              h(Badge, { variant: tones[row.original.level] }, () => t(`level.${row.original.level}`)),
              h('span', { class: 'truncate text-muted-foreground' }, owner(row.original)),
            ]),
          enableSorting: false,
          meta: { from: '3xl', facet: (value: string) => t(`level.${value}`) },
        }),
      ]),
  column.accessor('permissions', {
    header: () => t('term.permissions'),
    cell: ({ getValue }) => h(Badges, { items: getValue().map((name) => ({ key: name, label: permission(name), title: name })) }),
    enableSorting: false,
    meta: { from: '4xl' },
  }),
  column.accessor((key) => String(key.creator === null), {
    id: 'issued',
    header: () => t('keys.creator'),
    cell: ({ row }) => creator(row.original),
    enableSorting: false,
    meta: { muted: true, from: '5xl', ...(props.level === 'user' ? {} : { facet: (value: string) => t(`keys.origin.${value}`) }) },
  }),
  column.accessor('created_at', { header: () => t('term.created'), cell: ({ getValue }) => d(new Date(getValue()), 'date'), meta: { muted: true, from: '5xl' } }),
  column.accessor('expires_at', { header: () => t('keys.expires'), cell: ({ row }) => expiry(row.original) }),
  column.accessor('used_at', { header: () => t('term.last'), cell: ({ row }) => (row.original.used_at ? d(new Date(row.original.used_at), 'time') : t('ago.never')), meta: { muted: true, from: '3xl' } }),
  ...(props.revocable
    ? [
        column.display({
          id: 'revoke',
          cell: ({ row }) => {
            const button = (disabled: boolean) => h(Button, { variant: 'outline', size: 'xs', disabled, onClick: () => ask(row.original) }, () => t('ui.revoke'))
            return props.level === 'user' ? h(Personal, null, { default: ({ disabled }: { disabled: boolean }) => button(disabled) }) : button(false)
          },
          meta: { align: 'end' },
        }),
      ]
    : []),
])
</script>

<template>
  <DataTable
    :collection="list"
    :name="`keys-${level}`"
    :columns="columns"
  >
    <template #empty>
      {{ empty }}
    </template>
  </DataTable>

  <Confirm v-model:open="confirming" :title="t('keys.revoke.title', { name: target?.name })" :description="t('keys.revoke.detail')" :action="t('ui.revoke')" @confirm="target && emit('revoke', target)" />
</template>
