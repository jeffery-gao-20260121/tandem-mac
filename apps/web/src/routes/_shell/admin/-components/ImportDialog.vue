<script setup lang="ts">
import type { Change } from '@tandem/models/api'
import { CircleAlert, FileUp } from '@lucide/vue'
import { columnHelper, DataTable } from '@tandem/components'
import { useOptions } from '@tandem/composables'
import { ImportInput } from '@tandem/models/api'
import { useImportMembers, usePreviewMemberImport } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Alert, AlertDescription, AlertTitle } from '@tandem/shadcn/components/alert'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogDescription, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@tandem/shadcn/components/field'
import { ToggleGroup, ToggleGroupItem } from '@tandem/shadcn/components/toggle-group'
import { useForm } from '@tanstack/vue-form'
import { useFileDialog } from '@vueuse/core'
import { computed, h, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { useNames } from '../../../../composables'

const open = defineModel<boolean>('open', { required: true })

const { t, n } = useI18n()
const { trail } = useNames()

const modes = useOptions('mode', ImportInput.shape.mode.options)
const preview = usePreviewMemberImport()
const apply = useImportMembers()

const defaults: ImportInput = { csv: '', mode: 'merge' }

const form = useForm({
  defaultValues: defaults,
  onSubmit: ({ value }) => preview.mutate({ data: value }),
})

const values = form.useSelector((state) => state.values)
const mode = form.useSelector((state) => state.values.mode)
const file = ref('')

const { open: choose, onChange } = useFileDialog({ accept: '.csv,text/csv', multiple: false, reset: true })

onChange(async (files) => {
  const chosen = files?.[0]
  if (!chosen) return
  file.value = chosen.name
  form.setFieldValue('csv', await chosen.text())
})

const tally = (changes: Change[]) => ({
  create: n(changes.filter((change) => change.action === 'create').length, 'integer'),
  update: n(changes.filter((change) => change.action === 'update').length, 'integer'),
  deactivate: n(changes.filter((change) => change.action === 'deactivate').length, 'integer'),
})

const result = computed(() => preview.data.value)
const ready = computed(() => !!result.value && !result.value.issues.length && !!result.value.changes.length)

function run() {
  apply.mutate(
    { data: values.value },
    {
      onSuccess: (imported) => {
        toast.success(t('members.imported', tally(imported.changes)))
        open.value = false
      },
    },
  )
}

watch(values, () => preview.reset(), { deep: true })

watch(open, (value) => {
  if (!value) return
  form.reset()
  file.value = ''
  preview.reset()
})

const tones = { create: 'green', update: 'blue', deactivate: 'red' } as const

const column = columnHelper<Change>()
const columns = column.columns([
  column.accessor('action', { header: () => t('term.change'), cell: ({ getValue }) => h(Badge, { variant: tones[getValue()] }, () => t(`change.${getValue()}`)) }),
  column.accessor('line', { header: () => t('members.line'), cell: ({ getValue }) => getValue() || '—', meta: { muted: true } }),
  column.accessor('after.email', { header: () => t('term.email') }),
  column.accessor('after.name', { header: () => t('term.name') }),
  column.display({
    id: 'unit',
    header: () => t('term.unit'),
    cell: ({ row }) => {
      const before = row.original.before?.unit
      const after = row.original.after.unit
      return before !== undefined && before !== after ? `${trail(before)} → ${trail(after)}` : trail(after)
    },
    meta: { muted: true },
  }),
  column.accessor('after.status', {
    header: () => t('term.status'),
    cell: ({ getValue }) => h(Badge, { variant: getValue() === 'active' ? 'green' : 'gray', dot: true }, () => t(`membership.${getValue()}`)),
  }),
])
</script>

<template>
  <Dialog v-model:open="open">
    <DialogScrollContent class="sm:max-w-3xl">
      <form class="grid gap-6" @submit.prevent="form.handleSubmit">
        <DialogHeader>
          <DialogTitle>{{ t('members.import') }}</DialogTitle>
          <DialogDescription>{{ t('members.columns') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="gap-5">
          <form.Field v-slot="{ field }" name="csv" :validators="{ onSubmit: ImportInput.shape.csv }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel>{{ t('members.file') }}</FieldLabel>
              <div class="flex items-center gap-3">
                <Button type="button" variant="outline" size="sm" @click="choose()">
                  <FileUp />
                  {{ t('members.choose') }}
                </Button>
                <span class="truncate text-muted-foreground">{{ file || t('members.unchosen') }}</span>
              </div>
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('members.missing') }}
              </FieldError>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="mode">
            <Field>
              <FieldLabel>{{ t('members.mode') }}</FieldLabel>
              <div>
                <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="field.state.value" :aria-label="t('members.mode')" @update:model-value="(value) => value && field.handleChange(value as typeof field.state.value)">
                  <ToggleGroupItem v-for="option in modes" :key="option.value" :value="option.value">
                    {{ option.label }}
                  </ToggleGroupItem>
                </ToggleGroup>
              </div>
              <FieldDescription>{{ t(`members.modes.${mode}`) }}</FieldDescription>
            </Field>
          </form.Field>
        </FieldGroup>

        <template v-if="result">
          <Alert v-if="result.issues.length" variant="destructive">
            <CircleAlert />
            <AlertTitle>{{ t('members.issues', { n: result.issues.length }, result.issues.length) }}</AlertTitle>
            <AlertDescription>
              <ul class="grid gap-1">
                <li v-for="issue in result.issues" :key="`${issue.line} ${issue.message}`">
                  {{ t('members.issue', { line: issue.line, message: issue.message }) }}
                </li>
              </ul>
            </AlertDescription>
          </Alert>
          <p class="text-muted-foreground">
            {{ t('members.summary', { ...tally(result.changes), unchanged: n(result.unchanged, 'integer') }) }}
          </p>
          <p v-if="result.units.length" class="text-muted-foreground">
            {{ t('members.units', { paths: result.units.join(t('ui.comma')) }) }}
          </p>
          <div v-if="result.changes.length" class="overflow-hidden rounded-lg border">
            <DataTable :columns="columns" :data="result.changes" :sortable="false" />
          </div>
        </template>

        <DialogFooter>
          <DialogClose as-child>
            <Button type="button" variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="submit" variant="outline" :disabled="preview.isPending.value">
            {{ t('members.preview') }}
          </Button>
          <Button type="button" :disabled="!ready || apply.isPending.value" @click="run">
            {{ t('members.apply') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogScrollContent>
  </Dialog>
</template>
