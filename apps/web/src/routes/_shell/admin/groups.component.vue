<script setup lang="ts">
import type { Group, Membership } from '@tandem/models/api'
import { Ellipsis, Pencil, Plus, Trash2, UserPlus, UsersRound } from '@lucide/vue'
import { Avatars, Board, columnHelper, Confirm, DataTable, Page, Panel, Person, Picker, Tag } from '@tandem/components'
import { useAccess, useFormats, usePlaceholder } from '@tandem/composables'
import { useAddGroupMember, useDeleteGroup, useListGroups, useListMembers, useRemoveGroupMember } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@tandem/shadcn/components/dropdown-menu'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@tandem/shadcn/components/empty'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { BindingDialog, Bindings, GroupDialog } from './-components'

const route = getRouteApi('/_shell/admin/groups')
const search = route.useSearch()
const navigate = route.useNavigate()

const { t } = useI18n()
const formats = useFormats()
const allows = useAccess()

const { data: groups, isPending, error } = useListGroups()
const { data: members } = useListMembers({ status: 'active' }, { query: { enabled: computed(() => allows({ permission: 'iam.members.read' })) } })
const { mutate: join } = useAddGroupMember()
const { mutate: leave } = useRemoveGroupMember()
const { mutate: remove } = useDeleteGroup()

const writable = computed(() => allows({ permission: 'iam.groups.write' }))
const placeholder = usePlaceholder({ isPending, error }, () => t('groups.empty'))
const selected = computed(() => groups.value?.find((group) => group.slug === search.value.group))
const candidates = computed(() =>
  (members.value ?? []).filter((member) => !selected.value?.members.some((item) => item.email === member.email)).map((member) => ({ value: member.email, label: member.name, detail: member.email })),
)

const select = (group?: Group) => navigate({ search: { group: group?.slug ?? '' }, replace: true })

const editing = ref(false)
const target = ref<Group>()
const adding = ref(false)
const deleting = ref(false)
const dropping = ref(false)
const leaving = ref<Membership>()
const joining = ref('')

function edit(group?: Group) {
  target.value = group
  editing.value = true
}

function add(email: string) {
  if (selected.value && email) join({ group: selected.value.slug, email: encodeURIComponent(email) }, { onSettled: () => (joining.value = '') })
}

function drop(member: Membership) {
  leaving.value = member
  dropping.value = true
}

function erase() {
  if (!selected.value) return
  remove({ group: selected.value.slug })
  select()
}

const tones = { manual: 'gray', synced: 'orange' } as const

const column = columnHelper<Group>()
const columns = column.columns([
  column.accessor((group) => `${group.name} ${group.slug}`, {
    id: 'group',
    header: () => t('term.group'),
    cell: ({ row }) => h('span', { class: 'flex flex-col' }, [h('span', { class: 'font-medium' }, row.original.name), h('span', { class: 'font-mono text-xs text-muted-foreground' }, row.original.slug)]),
  }),
  column.accessor('source', { header: () => t('term.source'), cell: ({ getValue }) => h(Tag, { tone: tones[getValue()] }, () => t(`source.${getValue()}`)) }),
  column.accessor('members', {
    header: () => t('term.members'),
    cell: ({ getValue }) =>
      h('span', { class: 'flex items-center gap-2' }, [
        h(Avatars, { names: getValue().map((member) => member.name) }),
        h('span', { class: 'tabular-nums' }, t('count.members', { n: formats.integer(getValue().length) }, getValue().length)),
      ]),
  }),
  column.accessor('bindings', { header: () => t('term.bindings'), cell: ({ getValue }) => formats.integer(getValue()), meta: { align: 'end' } }),
])

const membership = columnHelper<Membership>()
const listing = membership.columns([
  membership.accessor('name', { header: () => t('term.member'), cell: ({ row }) => h(Person, { name: row.original.name, detail: row.original.email }) }),
  membership.accessor('source', { header: () => t('term.source'), cell: ({ getValue }) => h(Tag, { tone: tones[getValue()] }, () => t(`source.${getValue()}`)) }),
  membership.display({
    id: 'remove',
    cell: ({ row }) =>
      writable.value && row.original.source === 'manual' ? h(Button, { variant: 'ghost', size: 'xs', class: 'text-bad hover:text-bad', onClick: () => drop(row.original) }, () => t('ui.remove')) : null,
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.admin.groups')" :description="t('groups.description')">
    <template v-if="writable" #actions>
      <Button size="sm" @click="edit()">
        <Plus />
        {{ t('groups.create') }}
      </Button>
    </template>

    <Board class="items-start xl:grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)]">
      <Panel :title="t('groups.list')" :description="t('groups.note')" flush>
        <DataTable :columns="columns" :data="groups ?? []" :sortable="false" @open="select">
          <template #empty>
            {{ placeholder }}
          </template>
        </DataTable>
      </Panel>

      <div v-if="selected" class="flex flex-col gap-4">
        <Panel :title="selected.name" :description="t('groups.members', { n: formats.integer(selected.members.length) }, selected.members.length)" flush>
          <template #actions>
            <Picker v-if="writable" v-model="joining" class="w-48" :options="candidates" :label="t('groups.add')" :icon="UserPlus" @update:model-value="add" />
            <DropdownMenu v-if="writable && selected.source === 'manual'">
              <DropdownMenuTrigger as-child>
                <Button variant="outline" size="icon-sm" :aria-label="t('ui.actions')">
                  <Ellipsis />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="w-40">
                <DropdownMenuItem @select="edit(selected)">
                  <Pencil />
                  {{ t('groups.rename') }}
                </DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem variant="destructive" @select="deleting = true">
                  <Trash2 />
                  {{ t('ui.delete') }}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </template>
          <p v-if="selected.source === 'synced'" class="border-t bg-muted/40 px-5 py-2 text-xs text-muted-foreground">
            {{ t('groups.synced') }}
          </p>
          <DataTable :columns="listing" :data="selected.members" :sortable="false">
            <template #empty>
              {{ t('groups.vacant') }}
            </template>
          </DataTable>
        </Panel>
        <Bindings :params="{ principal: `group:${selected.slug}` }" :title="t('groups.bindings')" :creatable="allows({ permission: 'iam.bindings.write' })" @create="adding = true">
          <template v-if="allows({ permission: 'iam.bindings.write' })" #actions>
            <Button variant="outline" size="sm" class="font-normal" @click="adding = true">
              <Plus class="text-muted-foreground" />
              {{ t('bindings.create') }}
            </Button>
          </template>
        </Bindings>
      </div>
      <Empty v-else class="border bg-card">
        <EmptyHeader>
          <EmptyMedia variant="icon">
            <UsersRound />
          </EmptyMedia>
          <EmptyTitle>{{ t('groups.pick') }}</EmptyTitle>
          <EmptyDescription>{{ t('groups.only') }}</EmptyDescription>
        </EmptyHeader>
      </Empty>
    </Board>

    <GroupDialog v-model:open="editing" :group="target" @saved="(group) => select(group)" />
    <template v-if="selected">
      <BindingDialog v-model:open="adding" :principal="`group:${selected.slug}`" :name="selected.name" />
      <Confirm v-model:open="deleting" :title="t('groups.remove.title', { name: selected.name })" :description="t('groups.remove.detail')" :action="t('ui.delete')" @confirm="erase" />
      <Confirm
        v-model:open="dropping"
        :title="t('groups.leave.title', { name: leaving?.name, group: selected.name })"
        :description="t('groups.leave.detail')"
        :action="t('ui.remove')"
        @confirm="leaving && leave({ group: selected.slug, email: encodeURIComponent(leaving.email) })"
      />
    </template>
  </Page>
</template>
