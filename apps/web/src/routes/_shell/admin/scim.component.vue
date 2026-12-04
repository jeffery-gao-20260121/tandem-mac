<script setup lang="ts">
import { Copy, FolderSync, Plus } from '@lucide/vue'
import { Confirm, Page, Panel, Strip } from '@tandem/components'
import { useAccess, useCopy, useFormats, usePlaceholder } from '@tandem/composables'
import { useGetScim, useListGroups, useListMembers, useRevokeIamKey, useStopScim } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Card } from '@tandem/shadcn/components/card'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { KeyDialog, Keys } from '../../../components'

const { t, d } = useI18n()
const formats = useFormats()
const copy = useCopy()
const allows = useAccess()

const { data: sync, isPending, error } = useGetScim()
const { data: roster } = useListMembers(() => ({ status: ['active' as const], limit: 1 }), { query: { enabled: computed(() => allows({ permission: 'iam.members.read' })) } })
const { data: teams } = useListGroups(() => ({ limit: 1 }), { query: { enabled: computed(() => allows({ permission: 'iam.groups.read' })) } })
const { mutate: revoke } = useRevokeIamKey()
const { mutate: stop, isPending: stopping } = useStopScim()

const placeholder = usePlaceholder({ isPending, error }, () => t('scim.none'))
const steps = ['provider', 'connect', 'assign'] as const

const latest = computed(() => (sync.value?.keys ?? []).map((key) => key.used_at).filter((value): value is string => !!value).sort().at(-1))
const metrics = computed(() => {
  const members = sync.value?.members ?? 0
  const groups = sync.value?.groups ?? 0
  const keys = sync.value?.keys ?? []
  const used = keys.filter((key) => key.used_at).length
  const active = roster.value?.total ?? members
  const all = teams.value?.total ?? groups
  return [
    {
      label: t('scim.members'),
      value: formats.integer(members),
      hint: t('scim.owned'),
      detail: members ? t('scim.share', { n: formats.integer(active) }) : t('scim.zero.members'),
      ticks: { value: members, total: active, labels: [t('scim.synced', { n: formats.integer(members) }), t('scim.share', { n: formats.integer(active) })] as [string, string] },
    },
    {
      label: t('scim.groups'),
      value: formats.integer(groups),
      hint: t('scim.owned'),
      detail: groups ? t('scim.teams', { n: formats.integer(all) }) : t('scim.zero.groups'),
      ticks: { value: groups, total: all, labels: [t('scim.synced', { n: formats.integer(groups) }), t('scim.teams', { n: formats.integer(all) })] as [string, string], color: 'var(--chart-2)' },
    },
    {
      label: t('scim.keys'),
      value: formats.integer(keys.length),
      hint: t('scim.key'),
      detail: keys.length ? (latest.value ? t('scim.lately', { time: d(new Date(latest.value), 'time') }) : t('scim.zero.last')) : t('scim.zero.keys'),
      ticks: { value: used, total: keys.length, labels: [t('scim.called', { n: formats.integer(used) }), t('keys.all', { n: formats.integer(keys.length) })] as [string, string] },
    },
  ]
})

const creating = ref(false)
const confirming = ref(false)
</script>

<template>
  <Page :title="t('shell.pages.admin.scim')" :description="t('scim.description')">
    <Strip :items="metrics" />

    <Panel :title="t('scim.endpoint')" :description="t('scim.base')">
        <div class="flex items-center gap-2 rounded-lg border bg-muted/60 py-1.5 pr-1.5 pl-3">
          <FolderSync class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          <code class="min-w-0 flex-1 truncate font-mono text-[13px]">{{ sync?.url ?? '…' }}</code>
          <Button variant="ghost" size="icon-sm" :disabled="!sync" :aria-label="t('ui.copy')" @click="sync && copy(sync.url)">
            <Copy />
          </Button>
        </div>
        <ol class="grid gap-3 md:grid-cols-3">
          <li v-for="(step, index) in steps" :key="step" class="flex gap-3">
            <span class="grid size-6 shrink-0 place-items-center rounded-full border bg-card text-xs font-semibold text-muted-foreground">{{ index + 1 }}</span>
            <span class="flex flex-col gap-0.5">
              <span class="font-medium">{{ t(`scim.steps.${step}.title`) }}</span>
              <span class="text-muted-foreground">{{ t(`scim.steps.${step}.detail`) }}</span>
            </span>
          </li>
        </ol>
      </Panel>

    <Panel :title="t('scim.keys')" :description="t('scim.key')" flush>
      <template #actions>
        <Button size="sm" @click="creating = true">
          <Plus />
          {{ t('scim.create') }}
        </Button>
      </template>
      <Keys level="organization" :permission="['iam.scim']" :placeholder="placeholder" @revoke="(key) => revoke({ id: key.id })" />
    </Panel>

    <section class="flex flex-col gap-3">
      <h2 class="text-[15px] font-semibold tracking-tight text-bad">
        {{ t('scim.danger') }}
      </h2>
      <Card class="flex-row flex-wrap items-center gap-x-6 gap-y-3 border-bad/40 px-5 py-4 shadow-none">
        <div class="flex min-w-0 flex-1 basis-72 flex-col gap-1">
          <p class="font-medium">
            {{ t('scim.stop.action') }}
          </p>
          <p class="text-muted-foreground">
            {{ t('scim.stop.detail') }}
          </p>
        </div>
        <Button variant="outline" size="sm" class="border-bad/40 text-bad hover:bg-bad/5 hover:text-bad" :disabled="stopping || !sync" @click="confirming = true">
          {{ t('scim.stop.action') }}
        </Button>
      </Card>
    </section>

    <KeyDialog v-model:open="creating" level="organization" :fixed="['iam.scim']" />
    <Confirm v-model:open="confirming" :title="t('scim.stop.title')" :description="t('scim.stop.detail')" :action="t('scim.stop.action')" @confirm="stop()" />
  </Page>
</template>
