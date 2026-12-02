<script setup lang="ts">
import type { Assignment, Prefix } from '@tandem/models'
import { ArrowLeft, ChevronRight, Folder, FolderTree, Plus, Users } from '@lucide/vue'
import { Board, Choice, columnHelper, DataTable, Page, Panel, Segment, Tag } from '@tandem/components'
import { useOptions } from '@tandem/composables'
import { Role } from '@tandem/models'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldGroup, FieldLabel } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { Tooltip, TooltipContent, TooltipTrigger } from '@tandem/shadcn/components/tooltip'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useCrumb } from '../../-components'
import { useNamespaces } from '../../../../composables'
import { assignments, children, effective, headcount, tree } from '../../../../utils'

const route = getRouteApi('/_shell/admin/namespaces/$')
const params = route.useParams()

const { t, n } = useI18n()
const { name, trail, format } = useNamespaces()

const prefix = computed(() => (params.value._splat || '*') as Prefix)
const known = computed(() => prefix.value === '*' || tree.some((item) => item.path === prefix.value))
const grants = computed(() => assignments(prefix.value))
const settings = computed(() => effective(prefix.value))
const below = computed(() => children(prefix.value))
const shown = (value: Prefix) => (value === '*' ? name(value) : value)

useCrumb(() => name(prefix.value))

const roles = useOptions('role', Role.options)
const kinds = useOptions('principal', ['user', 'namespace'] as const)
const adding = ref(false)
const form = ref<{ kind: 'user' | 'namespace'; name: string; role: Role }>({ kind: 'user', name: '', role: 'read' })

function start() {
  form.value = { kind: 'user', name: '', role: 'read' }
  adding.value = true
}

const tones = { self: 'blue', ancestor: 'gray', descendant: 'orange' } as const

const column = columnHelper<Assignment>()
const columns = column.columns([
  column.accessor('principal', { header: () => t('term.principal'), cell: ({ getValue }) => h('span', { class: 'font-mono text-xs font-medium' }, getValue()) }),
  column.accessor('role', {
    header: () => t('term.role'),
    cell: ({ row }) =>
      row.original.relation === 'self'
        ? h(Choice<Role>, { modelValue: row.original.role, options: roles.value, label: t('term.role'), class: 'h-7' })
        : h(Tag, () => t(`role.${row.original.role}`)),
  }),
  column.accessor('prefix', { header: () => t('term.prefix'), cell: ({ getValue }) => h('span', { class: 'font-mono text-xs' }, getValue()) }),
  column.accessor('relation', { header: () => t('term.relation'), cell: ({ getValue }) => h(Tag, { tone: tones[getValue()] }, () => t(`relation.${getValue()}`)) }),
  column.display({
    id: 'withdraw',
    cell: ({ row }) =>
      row.original.relation === 'self'
        ? h(Button, { variant: 'ghost', size: 'xs', class: 'text-bad hover:text-bad' }, () => t('namespace.withdraw'))
        : h(Tooltip, null, {
            default: () => [
              h(TooltipTrigger, { asChild: true }, () => h('span', { tabindex: 0 }, h(Button, { variant: 'ghost', size: 'xs', disabled: true }, () => t('namespace.withdraw')))),
              h(TooltipContent, () => t(row.original.relation === 'ancestor' ? 'namespace.inherited' : 'namespace.below')),
            ],
          }),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page v-if="!known" :title="prefix">
    <Panel :title="t('namespace.missing')">
      <p class="text-muted-foreground">
        {{ t('namespace.missingDetail') }}
      </p>
      <Button variant="outline" size="sm" class="w-fit font-normal" as-child>
        <Link to="/admin/namespaces">
          <ArrowLeft class="text-muted-foreground" />
          {{ t('namespace.back') }}
        </Link>
      </Button>
    </Panel>
  </Page>

  <Page
    v-else
    :title="trail(prefix)"
    :description="t('namespace.summary', { path: prefix, people: n(headcount(prefix), 'integer'), children: n(below.length, 'integer') })"
  >
    <template #actions>
      <Button variant="ghost" size="sm" class="font-normal" as-child>
        <Link to="/admin/namespaces">
          <ArrowLeft />
          {{ t('namespace.back') }}
        </Link>
      </Button>
      <Button size="sm" @click="start">
        <Plus />
        {{ t('namespace.grant') }}
      </Button>
    </template>

    <Board class="items-start xl:grid-cols-[1.55fr_1fr]">
      <Panel :title="t('namespace.grants')" flush>
        <template #actions>
          <span class="hidden text-xs text-muted-foreground lg:inline">{{ t('namespace.inherited') }}</span>
        </template>
        <DataTable :columns="columns" :data="grants" :sortable="false" />
      </Panel>

      <Panel :title="t('namespace.policies')">
        <ul class="-my-2.5 divide-y">
          <li v-for="item in settings" :key="item.key" class="flex items-center gap-3 py-2.5">
            <div class="min-w-0 flex-1 space-y-1">
              <p class="truncate">
                {{ t(`policy.${item.key}.label`) }}
              </p>
              <Tag v-if="item.prefix === prefix" :tone="prefix === '*' ? 'blue' : 'orange'">
                {{ prefix === '*' ? t('namespaces.defaults') : t('namespace.own') }}
              </Tag>
              <p v-else class="text-xs text-muted-foreground">
                {{ t('namespace.from', { prefix: shown(item.prefix) }) }}
              </p>
            </div>
            <span class="font-medium tabular-nums">{{ format(item) }}</span>
            <Button v-if="prefix !== '*'" variant="ghost" size="xs" class="w-16 font-normal text-muted-foreground">
              {{ item.prefix === prefix ? t('namespace.restore') : t('namespace.override') }}
            </Button>
          </li>
        </ul>
      </Panel>
    </Board>

    <Panel :title="t('namespace.children')" flush>
      <template #actions>
        <Button variant="outline" size="sm" class="font-normal" as-child>
          <Link to="/admin/people" :search="{ namespace: prefix === '*' ? '' : prefix }">
            <Users class="text-muted-foreground" />
            {{ t('namespace.members', { n: n(headcount(prefix), 'integer') }) }}
          </Link>
        </Button>
      </template>
      <ul v-if="below.length" class="divide-y border-t">
        <li v-for="item in below" :key="item.path">
          <Link to="/admin/namespaces/$" :params="{ _splat: item.path }" class="flex items-center gap-3 px-5 py-3 hover:bg-muted/40">
            <span class="grid size-7 shrink-0 place-items-center rounded-md bg-primary/10 text-primary" aria-hidden="true">
              <component :is="children(item.path).length ? FolderTree : Folder" class="size-3.5" />
            </span>
            <span class="flex min-w-0 flex-1 flex-col">
              <span class="truncate font-medium">{{ name(item.path) }}</span>
              <span class="truncate font-mono text-xs text-muted-foreground">{{ item.path }}</span>
            </span>
            <span class="text-muted-foreground tabular-nums">{{ t('namespace.size', { people: n(headcount(item.path), 'integer'), children: n(children(item.path).length, 'integer') }) }}</span>
            <ChevronRight class="size-4 text-muted-foreground" />
          </Link>
        </li>
      </ul>
      <p v-else class="border-t px-5 py-4 text-muted-foreground">
        {{ t('namespace.none') }}
      </p>
    </Panel>

    <Dialog v-model:open="adding">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{{ t('namespace.dialog.title') }}</DialogTitle>
          <DialogDescription>{{ t('namespace.dialog.description', { prefix: shown(prefix) }) }}</DialogDescription>
        </DialogHeader>
        <FieldGroup>
          <Field>
            <FieldLabel>{{ t('namespace.dialog.kind') }}</FieldLabel>
            <div>
              <Segment v-model="form.kind" :options="kinds" :label="t('namespace.dialog.kind')" class="w-fit" />
            </div>
          </Field>
          <Field>
            <FieldLabel for="principal">
              {{ t('term.principal') }}
            </FieldLabel>
            <div class="flex items-center rounded-md border focus-within:ring-3 focus-within:ring-ring/50">
              <span class="pl-3 font-mono text-xs text-muted-foreground">{{ form.kind }}:</span>
              <Input id="principal" v-model="form.name" class="border-0 pl-1 font-mono shadow-none focus-visible:ring-0" :placeholder="t('namespace.dialog.placeholder')" />
            </div>
          </Field>
          <Field>
            <FieldLabel>{{ t('term.role') }}</FieldLabel>
            <div>
              <Segment v-model="form.role" :options="roles" :label="t('term.role')" class="w-fit" />
            </div>
            <FieldDescription>{{ t(`namespace.roles.${form.role}`) }}</FieldDescription>
          </Field>
        </FieldGroup>
        <DialogFooter>
          <DialogClose as-child>
            <Button variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button @click="adding = false">
            {{ t('namespace.dialog.submit') }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </Page>
</template>
