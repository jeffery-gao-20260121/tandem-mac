<script setup lang="ts">
import type { Policy, Prefix } from '@tandem/models'
import { Globe } from '@lucide/vue'
import { Board, Choice, columnHelper, DataTable, Page, Panel } from '@tandem/components'
import { Button } from '@tandem/shadcn/components/button'
import { Field, FieldContent, FieldDescription, FieldGroup, FieldLabel, FieldSeparator } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { Switch } from '@tandem/shadcn/components/switch'
import { useNavigate } from '@tanstack/vue-router'
import { h, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useNamespaces } from '../../../composables'
import { policies } from '../../../utils'

type Override = Policy & { prefix: Prefix }

const { t } = useI18n()
const { name, format } = useNamespaces()
const navigate = useNavigate()

const defaults = policies.filter((policy) => policy.prefix === '*')
const fallback = (key: Policy['key']) => defaults.find((policy) => policy.key === key)!
const value = (key: Policy['key']) => String(fallback(key).value)

const toggles = ['content_upload', 'capture_images'] as const
const limits = ['max_chars'] as const
const rules = ['min_plugin_version', 'heavy_user_ratio', 'low_usage_turns'] as const

const zone = ref(value('report_timezone'))
const zones = ['Asia/Shanghai', 'Asia/Hong_Kong', 'Asia/Tokyo', 'America/New_York', 'America/Los_Angeles', 'Europe/London', 'UTC'].map((item) => ({ value: item, label: item }))

const overrides: Override[] = policies.filter((policy) => policy.prefix !== '*')
const open = (row: Override) => navigate({ to: '/admin/namespaces/$', params: { _splat: row.prefix } })

const column = columnHelper<Override>()
const columns = column.columns([
  column.accessor('prefix', {
    header: () => t('term.namespace'),
    cell: ({ getValue }) =>
      h('span', { class: 'flex flex-col' }, [h('span', { class: 'font-medium' }, name(getValue())), h('span', { class: 'font-mono text-xs text-muted-foreground' }, getValue())]),
  }),
  column.accessor('key', { header: () => t('namespace.policies'), cell: ({ getValue }) => t(`policy.${getValue()}.label`) }),
  column.display({ id: 'value', header: () => t('term.value'), cell: ({ row }) => h('span', { class: 'font-medium' }, format(row.original)) }),
  column.display({ id: 'default', header: () => t('term.default'), cell: ({ row }) => format(fallback(row.original.key)), meta: { muted: true } }),
])
</script>

<template>
  <Page :title="t('shell.pages.settings')" :description="t('settings.description')">
    <template #actions>
      <Button variant="outline" size="sm" class="font-normal">
        {{ t('ui.discard') }}
      </Button>
      <Button size="sm">
        {{ t('ui.save') }}
      </Button>
    </template>

    <Board class="items-start xl:grid-cols-2">
      <Panel :title="t('settings.content')">
        <FieldGroup>
          <Field v-for="key in toggles" :key="key" orientation="horizontal">
            <FieldContent>
              <FieldLabel :for="key">
                {{ t(`policy.${key}.label`) }}
              </FieldLabel>
              <FieldDescription>{{ t(`policy.${key}.detail`) }}</FieldDescription>
            </FieldContent>
            <Switch :id="key" :default-value="fallback(key).value === true" />
          </Field>
          <FieldSeparator />
          <Field v-for="key in limits" :key="key">
            <FieldLabel :for="key">
              {{ t(`policy.${key}.label`) }}
            </FieldLabel>
            <Input :id="key" type="number" :default-value="value(key)" class="shadow-none" />
            <FieldDescription>{{ t(`policy.${key}.detail`) }}</FieldDescription>
          </Field>
        </FieldGroup>
      </Panel>
      <Panel :title="t('settings.rules')">
        <FieldGroup>
          <Field>
            <FieldLabel>
              {{ t('policy.report_timezone.label') }}
            </FieldLabel>
            <Choice v-model="zone" :options="zones" :label="t('policy.report_timezone.label')" :icon="Globe" size="default" class="w-full" />
            <FieldDescription>{{ t('policy.report_timezone.detail') }}</FieldDescription>
          </Field>
          <Field v-for="key in rules" :key="key">
            <FieldLabel :for="key">
              {{ t(`policy.${key}.label`) }}
            </FieldLabel>
            <Input :id="key" :default-value="value(key)" class="shadow-none" />
            <FieldDescription>{{ t(`policy.${key}.detail`) }}</FieldDescription>
          </Field>
        </FieldGroup>
      </Panel>
    </Board>

    <Panel :title="t('settings.exceptions')" flush>
      <template #actions>
        <span class="text-xs text-muted-foreground">{{ t('settings.exceptionsNote') }}</span>
      </template>
      <DataTable :columns="columns" :data="overrides" :sortable="false" @open="open" />
    </Panel>
  </Page>
</template>
