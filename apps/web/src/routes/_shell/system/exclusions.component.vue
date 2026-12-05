<script setup lang="ts">
import type { Exclusion } from '@tandem/models/api'
import { Plus, ShieldOff } from '@lucide/vue'
import { columnHelper, Confirm, DataTable, Page, Panel } from '@tandem/components'
import { useCollection, usePlaceholder } from '@tandem/composables'
import { useDeleteSystemExclusion } from '@tandem/queries/api'
import { Alert, AlertDescription } from '@tandem/shadcn/components/alert'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { computed, h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useGlossary } from '../../../composables'
import { exclusions } from '../../../utils'
import { ExclusionDialog } from './-components'

const { t, d } = useI18n()
const { describe } = useGlossary()

const list = useCollection(exclusions)
const placeholder = usePlaceholder({ isPending: computed(() => list.pending), error: computed(() => list.error) }, () => t('exclusions.empty'))
const { mutate: remove } = useDeleteSystemExclusion()

const creating = ref(false)
const confirming = ref(false)
const target = ref<Exclusion>()

function ask(exclusion: Exclusion) {
  target.value = exclusion
  confirming.value = true
}

const column = columnHelper<Exclusion>()
const columns = column.columns([
  column.accessor('organization_name', {
    header: () => t('exclusions.scope'),
    cell: ({ getValue }) => getValue() ?? h(Badge, { variant: 'orange' }, () => t('exclusions.everywhere')),
    enableSorting: false,
  }),
  column.accessor('selector', {
    header: () => t('exclusions.conditions'),
    cell: ({ getValue }) => h('span', { class: 'whitespace-normal' }, describe(getValue())),
    enableSorting: false,
  }),
  column.accessor('created_at', { header: () => t('term.created'), cell: ({ getValue }) => d(new Date(getValue()), 'time'), meta: { muted: true, from: '3xl' } }),
  column.display({
    id: 'delete',
    cell: ({ row }) => h(Button, { variant: 'outline', size: 'xs', onClick: () => ask(row.original) }, () => t('ui.delete')),
    meta: { align: 'end' },
  }),
])
</script>

<template>
  <Page :title="t('shell.pages.system.exclusions')" :description="t('exclusions.description')">
    <template #actions>
      <Button size="sm" @click="creating = true">
        <Plus />
        {{ t('exclusions.create') }}
      </Button>
    </template>

    <Alert variant="info">
      <ShieldOff />
      <AlertDescription>{{ t('exclusions.notice') }}</AlertDescription>
    </Alert>

    <Panel :title="t('exclusions.list')" flush>
      <DataTable :collection="list" name="exclusions" :columns="columns">
        <template #empty>
          {{ placeholder }}
        </template>
      </DataTable>
    </Panel>

    <ExclusionDialog v-model:open="creating" />
    <Confirm
      v-if="target"
      v-model:open="confirming"
      :title="t('exclusions.remove.title', { exclusion: describe(target.selector) })"
      :description="t('exclusions.remove.detail', { scope: target.organization_name ?? t('exclusions.everywhere') })"
      :action="t('ui.delete')"
      @confirm="remove({ id: target.id })"
    />
  </Page>
</template>
