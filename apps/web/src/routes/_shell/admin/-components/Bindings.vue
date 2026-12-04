<script setup lang="ts">
import type { Binding, ListBindingsParams } from '@tandem/models/api'
import { Plus } from '@lucide/vue'
import { anchors, parse } from '@tandem/common'
import { columnHelper, Confirm, DataTable, Panel } from '@tandem/components'
import { useAccess, useCollection, usePlaceholder } from '@tandem/composables'
import { getListBindingsQueryKey, getListBindingsUrl, listBindings, useDeleteBinding, useListBindings, useListProjects } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIdentity, useNames, useRegistry } from '../../../../composables'
import Principal from './Principal.vue'

const props = withDefaults(defineProps<{ params?: ListBindingsParams; creatable?: boolean; title?: string }>(), {
  params: () => ({}),
  creatable: false,
  title: undefined,
})

const emit = defineEmits<{ create: [] }>()

const { t, n } = useI18n()
const allows = useAccess()
const { registry, role, permission } = useRegistry()
const { scope } = useNames()

const { me } = useIdentity()
const grouped = computed(() => !!props.params.node)
const { data: bindings, isPending, error } = useListBindings(() => ({ ...props.params, limit: 200 }), { query: { enabled: grouped } })
const list = useCollection({
  fetch: (params: ListBindingsParams, init?: RequestInit) => (grouped.value ? Promise.resolve({ items: [], next_cursor: null, total: 0, facets: {} }) : listBindings(params, init)),
  key: getListBindingsQueryKey,
  url: getListBindingsUrl,
  params: () => props.params,
})
const { data: projects } = useListProjects(() => ({ limit: 200 }), { query: { enabled: computed(() => allows({ permission: 'iam.projects.read' })) } })
const { mutate: remove } = useDeleteBinding()

const placeholder = usePlaceholder(
  { isPending: computed(() => (grouped.value ? isPending.value : list.pending)), error: computed(() => (grouped.value ? error.value : list.error)) },
  () => t('bindings.empty'),
)
const rows = computed(() => bindings.value?.items ?? [])
const relations = ['own', 'inherited', 'descendant'] as const
const groups = computed(() =>
  relations.map((relation) => ({ relation, rows: rows.value.filter((binding) => binding.relation === relation) })).filter((group) => group.relation === 'own' || group.rows.length),
)

const relative = (value: string) => {
  const target = parse(value)
  return !target.value && !!registry.value?.scopes.find((type) => type.name === target.type)?.relative
}

function nodes(value: string) {
  const target = parse(value)
  if (relative(value)) return ['organization']
  if (target.type === 'project') return anchors(value, projects.value?.items.find((project) => project.slug === target.value)?.unit)
  return [value]
}

const writable = (binding: Binding) => allows({ permission: 'iam.bindings.write', anchors: nodes(binding.scope) })

const confirming = ref(false)
const target = ref<Binding>()
const own = computed(() => !!target.value && target.value.principal === `user:${me.value?.member?.id}` && target.value.permissions.includes('iam.bindings.write'))

function ask(binding: Binding) {
  target.value = binding
  confirming.value = true
}

const column = columnHelper<Binding>()
const columns = (relation?: Binding['relation']) =>
  column.columns([
    column.accessor('principal', {
      header: () => t('term.principal'),
      cell: ({ row }) => h(Principal, { principal: row.original.principal, name: row.original.name, email: row.original.email, size: row.original.size, class: relation === 'inherited' ? 'opacity-70' : undefined }),
    }),
    column.accessor('role', { header: () => t('term.role'), cell: ({ getValue }) => h(Badge, { variant: 'blue' }, () => role(getValue())), meta: { facet: (value: string) => role(value) } }),
    column.accessor('scope', {
      header: () => t(relation === 'inherited' ? 'bindings.source' : 'term.scope'),
      cell: ({ getValue }) =>
        h('span', { class: 'flex flex-col' }, [
          h('span', { class: 'flex items-center gap-1.5' }, [scope(getValue()), relative(getValue()) ? h(Badge, { variant: 'gray' }, () => t('ui.relative')) : null]),
          parse(getValue()).value ? h('span', { class: 'font-mono text-xs text-muted-foreground' }, getValue()) : null,
        ]),
    }),
    column.accessor((binding) => binding.scope.split(':')[0] ?? '', { id: 'scope_type', header: () => t('bindings.by.scope'), cell: ({ getValue }) => t(`bindings.kinds.${getValue()}`), enableSorting: false, meta: { hidden: true, facet: (value: string) => t(`bindings.kinds.${value}`) } }),
    column.accessor((binding) => binding.principal.split(':')[0] ?? '', { id: 'principal_type', header: () => t('term.principal'), cell: ({ getValue }) => t(`principal.${getValue()}`), enableSorting: false, meta: { hidden: true, facet: (value: string) => t(`principal.${value}`) } }),
    column.accessor('permissions', {
      header: () => t('bindings.effective'),
      enableSorting: false,
      cell: ({ getValue }) => h('span', { class: 'tabular-nums', title: getValue().map(permission).join('\n') }, t('count.permissions', { n: n(getValue().length, 'integer') }, getValue().length)),
      meta: { align: 'end' },
    }),
    column.display({
      id: 'revoke',
      cell: ({ row }) =>
        (relation === undefined || relation === 'own') && writable(row.original)
          ? h(Button, { variant: 'ghost', size: 'xs', class: 'text-bad hover:text-bad', onClick: () => ask(row.original) }, () => t('bindings.withdraw'))
          : null,
      meta: { align: 'end' },
    }),
  ])
</script>

<template>
  <div class="flex flex-col gap-4">
    <Panel v-if="!grouped" :title="title ?? t('bindings.list')" flush>
      <template v-if="$slots.actions" #actions>
        <slot name="actions" />
      </template>
      <DataTable
        :collection="list"
        name="bindings"
        :columns="columns()"
      >
        <template #empty>
          <span class="flex flex-col items-center gap-3">
            {{ placeholder }}
            <Button v-if="creatable" variant="outline" size="sm" class="font-normal" @click="emit('create')">
              <Plus class="text-muted-foreground" />
              {{ t('bindings.create') }}
            </Button>
          </span>
        </template>
      </DataTable>
    </Panel>
    <Panel
      v-for="group in grouped ? groups : []"
      :key="group.relation ?? 'all'"
      :title="group.relation ? t(`relation.${group.relation}`) : (title ?? t('bindings.list'))"
      :description="group.relation ? t(`bindings.hints.${group.relation}`) : undefined"
      flush
    >
      <template v-if="group === groups[0] && $slots.actions" #actions>
        <slot name="actions" />
      </template>
      <DataTable :columns="columns(group.relation)" :data="group.rows" :sortable="false">
        <template #empty>
          <span class="flex flex-col items-center gap-3">
            {{ placeholder }}
            <Button v-if="creatable" variant="outline" size="sm" class="font-normal" @click="emit('create')">
              <Plus class="text-muted-foreground" />
              {{ t('bindings.create') }}
            </Button>
          </span>
        </template>
      </DataTable>
    </Panel>

    <Confirm
      v-model:open="confirming"
      :title="target ? t('bindings.revoke.title', { principal: target.name, role: role(target.role) }) : ''"
      :description="t(own ? 'bindings.revoke.self' : 'bindings.revoke.detail')"
      :action="t('bindings.withdraw')"
      @confirm="target && remove({ id: target.id })"
    />
  </div>
</template>
