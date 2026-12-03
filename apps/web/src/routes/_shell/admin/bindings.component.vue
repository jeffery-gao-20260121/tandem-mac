<script setup lang="ts">
import type { Binding } from '@tandem/models/api'
import { Plus, ShieldUser, UserRound, Waypoints } from '@lucide/vue'
import { Page, Picker } from '@tandem/components'
import { useAccess } from '@tandem/composables'
import { useListBindings } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { getRouteApi } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNames, useRegistry } from '../../../composables'
import { BindingDialog, Bindings } from './-components'

const route = getRouteApi('/_shell/admin/bindings')
const search = route.useSearch()
const navigate = route.useNavigate()
const update = (patch: Partial<typeof search.value>) => navigate({ search: (prev) => ({ ...prev, ...patch }), replace: true })

const { t } = useI18n()
const allows = useAccess()
const { role } = useRegistry()
const { scope } = useNames()

const { data: bindings } = useListBindings({})

const distinct = <T,>(values: T[]) => [...new Set(values)]
const principals = computed(() => [
  { value: '', label: t('bindings.everyone') },
  ...distinct((bindings.value ?? []).map((binding) => binding.principal)).map((value) => ({ value, label: bindings.value?.find((binding) => binding.principal === value)?.name ?? value, detail: value.slice(value.indexOf(':') + 1) })),
])
const roles = computed(() => [{ value: '', label: t('bindings.roles') }, ...distinct((bindings.value ?? []).map((binding) => binding.role)).map((value) => ({ value, label: role(value) }))])
const scopes = computed(() => [{ value: '', label: t('bindings.scopes') }, ...distinct((bindings.value ?? []).map((binding) => binding.scope)).map((value) => ({ value, label: scope(value), detail: value }))])

const filter = (binding: Binding) =>
  (!search.value.principal || binding.principal === search.value.principal) && (!search.value.role || binding.role === search.value.role) && (!search.value.scope || binding.scope === search.value.scope)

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

    <template #filters>
      <Picker :model-value="search.principal" class="w-56" :options="principals" :label="t('term.principal')" :icon="UserRound" @update:model-value="(principal) => update({ principal })" />
      <Picker :model-value="search.role" class="w-48" :options="roles" :label="t('term.role')" :icon="ShieldUser" @update:model-value="(value) => update({ role: value })" />
      <Picker :model-value="search.scope" class="w-56" :options="scopes" :label="t('term.scope')" :icon="Waypoints" @update:model-value="(value) => update({ scope: value })" />
    </template>

    <Bindings :filter="filter" :creatable="allows({ permission: 'iam.bindings.write' })" @create="adding = true" />

    <BindingDialog v-model:open="adding" />
  </Page>
</template>
