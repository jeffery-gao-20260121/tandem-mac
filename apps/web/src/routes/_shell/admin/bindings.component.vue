<script setup lang="ts">
import type { Bar } from '@tandem/components'
import { Plus } from '@lucide/vue'
import { Breakdown, Page, palette, Panel, Strip } from '@tandem/components'
import { useAccess, useFormats } from '@tandem/composables'
import { useListBindings } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRegistry } from '../../../composables'
import { BindingDialog, Bindings } from './-components'
import { counted } from '../../../utils'

const { t } = useI18n()
const formats = useFormats()
const allows = useAccess()
const { role } = useRegistry()

const { data: listing } = useListBindings(() => ({ limit: 200 }))

const facet = (name: string) => Object.entries(listing.value?.facets[name] ?? {}).sort((a, b) => b[1] - a[1])
const bars = (name: string, label: (key: string) => string): Bar[] => facet(name).map(([key, value], index) => ({ label: label(key), value, color: palette[index % palette.length] }))
const byScope = computed(() => bars('scope_type', (key) => t(`bindings.kinds.${key}`)))
const byRole = computed(() => bars('role', role))
const byPrincipal = computed(() => bars('principal_type', (key) => t(`principal.${key}`)))

const metrics = computed(() => {
  const total = listing.value?.total ?? 0
  const items = listing.value?.items ?? []
  const wide = listing.value?.facets.scope_type?.organization ?? 0
  const principals = new Set(items.map((binding) => binding.principal))
  const teams = [...principals].filter((principal) => principal.startsWith('group:')).length
  const top = byRole.value[0]
  return [
    { label: t('bindings.total'), value: formats.integer(total), parts: counted(byPrincipal.value, formats.integer), detail: byPrincipal.value.map((part) => `${part.label} ${formats.integer(part.value ?? 0)}`).join(' · ') || t('bindings.empty') },
    { label: t('bindings.wide'), value: formats.integer(wide), hint: t('bindings.whole'), ticks: { value: wide, total: total, labels: [t('bindings.kinds.organization') + ' ' + formats.integer(wide), t('ui.total', { n: formats.integer(total) }, total)] as [string, string] }, detail: wide ? t('bindings.whole') : t('bindings.narrow') },
    { label: t('term.role'), value: formats.integer(byRole.value.length), parts: counted(byRole.value, formats.integer, t('ui.other')), detail: top ? t('bindings.top', { role: top.label, n: formats.integer(top.value ?? 0) }) : t('bindings.empty') },
    {
      label: t('bindings.principals'),
      value: formats.integer(principals.size),
      detail: t('bindings.teams', { n: formats.integer(teams) }),
      parts: counted(
        [
          { label: t('principal.user'), value: principals.size - teams, color: palette[0] },
          { label: t('principal.group'), value: teams, color: palette[1] },
        ],
        formats.integer,
      ),
    },
  ]
})

const adding = ref(false)
</script>

<template>
  <Page :title="t('shell.pages.admin.bindings')" :description="t('bindings.description')">
    <template v-if="allows({ permission: 'iam.bindings.write' })" #actions>
      <Button size="sm" @click="adding = true">
        <Plus />
        {{ t('bindings.create') }}
      </Button>
    </template>

    <Strip :items="metrics" />

    <div v-if="listing?.total" class="grid items-stretch gap-4 xl:grid-cols-2">
      <Panel :title="t('bindings.by.scope')" :description="t('bindings.spread')">
        <Breakdown :items="byScope" :label="t('term.bindings')" :format="formats.integer" />
      </Panel>
      <Panel :title="t('bindings.by.role')" :description="t('bindings.share')">
        <Breakdown :items="byRole" :label="t('term.bindings')" :format="formats.integer" />
      </Panel>
    </div>

    <Bindings :creatable="allows({ permission: 'iam.bindings.write' })" @create="adding = true" />

    <BindingDialog v-model:open="adding" />
  </Page>
</template>
