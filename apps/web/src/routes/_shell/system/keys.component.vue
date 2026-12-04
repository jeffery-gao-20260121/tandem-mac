<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { Page, palette, Panel, Strip } from '@tandem/components'
import { useFormats } from '@tandem/composables'
import { useListSystemKeys, useRevokeSystemKey } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { KeyDialog, Keys } from '../../../components'
import { counted } from '../../../utils'

const { t, d } = useI18n()
const formats = useFormats()

const { data: listing } = useListSystemKeys(() => ({ limit: 200, issued: ['false' as const] }))
const { mutate: revoke } = useRevokeSystemKey()
const creating = ref(false)

const soon = Date.now() + 30 * 86_400_000
const metrics = computed(() => {
  const list = listing.value?.items ?? []
  const total = listing.value?.total ?? 0
  const ending = list.filter((key) => key.expires_at && new Date(key.expires_at).getTime() < soon)
  const first = ending.map((key) => key.expires_at ?? '').sort()[0]
  const unused = list.filter((key) => !key.used_at).length
  const writers = list.filter((key) => key.permissions.some((permission) => permission.startsWith('system.'))).length
  const parts = (['system', 'organization'] as const).map((level, index) => ({ label: t(`level.${level}`), value: listing.value?.facets.level?.[level] ?? 0, color: palette[index] }))
  return [
    { label: t('keys.active'), value: formats.integer(total), parts: counted(parts, formats.integer), detail: parts.map((part) => `${part.label} ${formats.integer(part.value)}`).join(' · ') },
    {
      label: t('keys.ending'),
      value: formats.integer(ending.length),
      hint: t('keys.month'),
      detail: first ? t('keys.first', { date: d(new Date(first), 'date') }) : t('keys.zero.ending'),
      ticks: { value: ending.length, total, labels: [t('keys.soon', { n: formats.integer(ending.length) }), t('keys.all', { n: formats.integer(total) })] as [string, string], color: 'var(--chart-2)' },
    },
    { label: t('keys.unused'), value: formats.integer(unused), ticks: { value: unused, total: total, labels: [t('keys.never', { n: formats.integer(unused) }), t('keys.all', { n: formats.integer(total) })] as [string, string], color: 'var(--chart-3)' }, detail: unused ? t('keys.idle', { n: formats.integer(unused) }) : t('keys.zero.unused') },
    {
      label: t('keys.writers'),
      value: formats.integer(writers),
      detail: writers ? t('keys.power') : t('keys.zero.none'),
      ticks: { value: writers, total: total, labels: [t('keys.carry', { n: formats.integer(writers) }), t('keys.all', { n: formats.integer(total) })] as [string, string], color: 'var(--chart-4)' },
    },
  ]
})
</script>

<template>
  <Page :title="t('shell.pages.system.keys')" :description="t('keys.about.system')">
    <template #actions>
      <Button size="sm" @click="creating = true">
        <Plus />
        {{ t('keys.create') }}
      </Button>
    </template>

    <Strip :items="metrics" />

    <Panel :title="t('keys.list')" flush>
      <Keys level="system" :placeholder="t('keys.empty')" @revoke="(key) => revoke({ id: key.id })" />
    </Panel>
    <KeyDialog v-model:open="creating" level="system" />
  </Page>
</template>
