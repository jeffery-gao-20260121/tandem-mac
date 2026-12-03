<script setup lang="ts">
import type { Binding, ListBindingsParams } from '@tandem/models/api'
import { Plus } from '@lucide/vue'
import { anchors, parse } from '@tandem/common'
import { columnHelper, Confirm, DataTable, Panel, Tag } from '@tandem/components'
import { useAccess, usePlaceholder } from '@tandem/composables'
import { useDeleteBinding, useListBindings, useListProjects } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIdentity, useNames, useRegistry } from '../../../../composables'
import Principal from './Principal.vue'

const props = withDefaults(defineProps<{ params?: ListBindingsParams; filter?: (binding: Binding) => boolean; creatable?: boolean; title?: string }>(), {
  params: () => ({}),
  filter: undefined,
  creatable: false,
  title: undefined,
})

const emit = defineEmits<{ create: [] }>()

const { t, n } = useI18n()
const allows = useAccess()
const { registry, role, permission } = useRegistry()
const { scope } = useNames()

const { email } = useIdentity()
const { data: bindings, isPending, error } = useListBindings(() => props.params)
const { data: projects } = useListProjects(undefined, { query: { enabled: computed(() => allows({ permission: 'iam.projects.read' })) } })
const { mutate: remove } = useDeleteBinding()

const placeholder = usePlaceholder({ isPending, error }, () => t('bindings.empty'))
const rows = computed(() => (bindings.value ?? []).filter((binding) => !props.filter || props.filter(binding)))
const relations = ['own', 'inherited', 'descendant'] as const
const groups = computed(() =>
  props.params.node
    ? relations.map((relation) => ({ relation, rows: rows.value.filter((binding) => binding.relation === relation) })).filter((group) => group.relation === 'own' || group.rows.length)
    : [{ relation: undefined, rows: rows.value }],
)

const relative = (value: string) => {
  const target = parse(value)
  return !target.value && !!registry.value?.scopes.find((type) => type.name === target.type)?.relative
}

function nodes(value: string) {
  const target = parse(value)
  if (relative(value)) return ['organization']
  if (target.type === 'project') return anchors(value, projects.value?.find((project) => project.slug === target.value)?.unit)
  return [value]
}

const writable = (binding: Binding) => allows({ permission: 'iam.bindings.write', anchors: nodes(binding.scope) })

const confirming = ref(false)
const target = ref<Binding>()
const own = computed(() => !!target.value && target.value.principal === `user:${email.value}` && target.value.permissions.includes('iam.bindings.write'))

function ask(binding: Binding) {
  target.value = binding
  confirming.value = true
}

const column = columnHelper<Binding>()
const columns = (relation?: Binding['relation']) =>
  column.columns([
    column.accessor('principal', {
      header: () => t('term.principal'),
      cell: ({ row }) => h(Principal, { principal: row.original.principal, name: row.original.name, size: row.original.size, class: relation === 'inherited' ? 'opacity-70' : undefined }),
    }),
    column.accessor('role', { header: () => t('term.role'), cell: ({ getValue }) => h(Tag, { tone: 'blue' }, () => role(getValue())) }),
    column.accessor('scope', {
      header: () => t(relation === 'inherited' ? 'bindings.source' : 'term.scope'),
      cell: ({ getValue }) =>
        h('span', { class: 'flex flex-col' }, [
          h('span', { class: 'flex items-center gap-1.5' }, [scope(getValue()), relative(getValue()) ? h(Tag, () => t('ui.relative')) : null]),
          parse(getValue()).value ? h('span', { class: 'font-mono text-xs text-muted-foreground' }, getValue()) : null,
        ]),
    }),
    column.accessor('permissions', {
      header: () => t('bindings.effective'),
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
    <Panel
      v-for="group in groups"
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
