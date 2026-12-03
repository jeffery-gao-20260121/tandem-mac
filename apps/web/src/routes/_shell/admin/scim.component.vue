<script setup lang="ts">
import { Copy, FolderSync, Plus } from '@lucide/vue'
import { Confirm, Metric, Page, Panel } from '@tandem/components'
import { useCopy, useFormats, usePlaceholder } from '@tandem/composables'
import { useGetScim, useRevokeIamKey, useStopScim } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Card } from '@tandem/shadcn/components/card'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { KeyDialog, Keys } from '../../../components'

const { t } = useI18n()
const formats = useFormats()
const copy = useCopy()

const { data: sync, isPending, error } = useGetScim()
const { mutate: revoke } = useRevokeIamKey()
const { mutate: stop, isPending: stopping } = useStopScim()

const placeholder = usePlaceholder({ isPending, error }, () => t('scim.none'))
const steps = ['provider', 'connect', 'assign'] as const

const creating = ref(false)
const confirming = ref(false)
</script>

<template>
  <Page :title="t('shell.pages.admin.scim')" :description="t('scim.description')">
    <div class="grid items-start gap-4 xl:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]">
      <Panel :title="t('scim.endpoint')" :description="t('scim.base')">
        <div class="flex items-center gap-2 rounded-lg border bg-muted/60 py-1.5 pr-1.5 pl-3">
          <FolderSync class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          <code class="min-w-0 flex-1 truncate font-mono text-[13px]">{{ sync?.url ?? '…' }}</code>
          <Button variant="ghost" size="icon-sm" :disabled="!sync" :aria-label="t('ui.copy')" @click="sync && copy(sync.url)">
            <Copy />
          </Button>
        </div>
        <ol class="grid gap-3">
          <li v-for="(step, index) in steps" :key="step" class="flex gap-3">
            <span class="grid size-6 shrink-0 place-items-center rounded-full border bg-card text-xs font-semibold text-muted-foreground">{{ index + 1 }}</span>
            <span class="flex flex-col gap-0.5">
              <span class="font-medium">{{ t(`scim.steps.${step}.title`) }}</span>
              <span class="text-muted-foreground">{{ t(`scim.steps.${step}.detail`) }}</span>
            </span>
          </li>
        </ol>
      </Panel>
      <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-1">
        <Metric :label="t('scim.members')" :value="sync ? formats.integer(sync.members) : '—'" :hint="t('scim.owned')" />
        <Metric :label="t('scim.groups')" :value="sync ? formats.integer(sync.groups) : '—'" :hint="t('scim.owned')" />
      </div>
    </div>

    <Panel :title="t('scim.keys')" :description="t('scim.key')" flush>
      <template #actions>
        <Button size="sm" @click="creating = true">
          <Plus />
          {{ t('scim.create') }}
        </Button>
      </template>
      <Keys level="organization" :keys="sync?.keys ?? []" :placeholder="placeholder" @revoke="(key) => revoke({ id: key.id })" />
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
