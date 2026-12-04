<script setup lang="ts">
import type { BindingInput } from '@tandem/models/api'
import { TriangleAlert } from '@lucide/vue'
import { anchors, holds, parse } from '@tandem/common'
import { Picker } from '@tandem/components'
import { useAccess } from '@tandem/composables'
import { useCreateBinding, useGetMe, useListProjects } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Alert, AlertDescription } from '@tandem/shadcn/components/alert'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogDescription, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldGroup, FieldLabel } from '@tandem/shadcn/components/field'
import { useForm } from '@tanstack/vue-form'
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ScopePicker } from '../../../../components'
import { useRegistry } from '../../../../composables'
import Principal from './Principal.vue'
import PrincipalPicker from './PrincipalPicker.vue'

const props = withDefaults(defineProps<{ scope?: string; principal?: string; name?: string }>(), { scope: 'organization', principal: '', name: '' })

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const allows = useAccess()
const { registry, roles, title, permission } = useRegistry()
const { data: me } = useGetMe()
const { data: projects } = useListProjects(() => ({ limit: 200 }), { query: { enabled: computed(() => allows({ permission: 'iam.projects.read' })) } })
const { mutate, isPending } = useCreateBinding()

const draft = (): BindingInput => ({ principal: props.principal, role: '', scope: props.scope })

const form = useForm({
  defaultValues: draft(),
  onSubmit: ({ value }) => mutate({ data: value }, { onSuccess: () => (open.value = false) }),
})

const values = form.useSelector((state) => state.values)

const catalog = computed(() => roles.value ?? (registry.value?.roles ?? []).map((preset) => ({ ...preset, name: '', predefined: true })))
const declared = computed(() => new Map((registry.value?.permissions ?? []).map((item) => [item.name, item])))
const choices = computed(() => {
  const kind = values.value.principal ? parse(values.value.principal).type : ''
  return catalog.value
    .filter((item) => !item.implicit && (!kind || item.permissions.some((name) => declared.value.get(name)?.principals.includes(kind))))
    .map((item) => ({ value: item.slug, label: title(item), detail: t(item.predefined ? 'roles.predefined' : 'roles.custom') }))
})

const analysis = computed(() => {
  const { principal, role, scope } = values.value
  const definition = catalog.value.find((item) => item.slug === role)
  if (!principal || !definition || !scope || !registry.value) return undefined
  const kind = parse(principal).type
  const target = parse(scope)
  const effective = definition.permissions.filter((name) => {
    const item = declared.value.get(name)
    return !!item && item.scopes.includes(target.type) && item.principals.includes(kind)
  })
  const relative = !target.value && !!registry.value.scopes.find((type) => type.name === target.type)?.relative
  const nodes = relative ? ['organization'] : target.type === 'project' ? anchors(scope, projects.value?.items.find((project) => project.slug === target.value)?.unit) : [scope]
  const held = me.value?.permissions ?? []
  const unrestricted = holds(held, { permission: 'iam.bindings.write', anchors: ['organization'] })
  return {
    effective,
    ineffective: definition.permissions.filter((name) => !effective.includes(name)),
    writable: holds(held, { permission: 'iam.bindings.write', anchors: nodes }),
    missing: unrestricted ? [] : effective.filter((name) => !holds(held, { permission: name, anchors: nodes })),
  }
})

const ready = computed(() => !!analysis.value && !!analysis.value.effective.length && analysis.value.writable && !analysis.value.missing.length)

watch(open, (value) => {
  if (value) form.reset(draft())
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogScrollContent class="sm:max-w-xl">
      <form class="grid gap-6" @submit.prevent="form.handleSubmit">
        <DialogHeader>
          <DialogTitle>{{ t('bindings.create') }}</DialogTitle>
          <DialogDescription>{{ t('bindings.about') }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="gap-5">
          <form.Field v-slot="{ field }" name="principal">
            <Field>
              <FieldLabel>{{ t('term.principal') }}</FieldLabel>
              <Principal v-if="principal" :principal="principal" :name="name" />
              <PrincipalPicker v-else :model-value="field.state.value" @update:model-value="field.handleChange" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="role">
            <Field>
              <FieldLabel>{{ t('term.role') }}</FieldLabel>
              <Picker class="w-full" :model-value="field.state.value" :options="choices" :label="t('bindings.role')" @update:model-value="field.handleChange" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="scope">
            <Field>
              <FieldLabel>{{ t('term.scope') }}</FieldLabel>
              <ScopePicker class="w-full" relative :model-value="field.state.value" :label="t('bindings.scope')" @update:model-value="field.handleChange" />
            </Field>
          </form.Field>
        </FieldGroup>

        <template v-if="analysis">
          <section class="grid gap-3 rounded-lg border bg-muted/40 p-3.5">
            <div class="grid gap-2">
              <p class="text-xs font-medium text-foreground/80">
                {{ t('bindings.effects', { n: analysis.effective.length }, analysis.effective.length) }}
              </p>
              <p v-if="analysis.effective.length" class="flex flex-wrap gap-1">
                <Badge v-for="name in analysis.effective" :key="name" variant="blue" :title="name">
                  {{ permission(name) }}
                </Badge>
              </p>
            </div>
            <div v-if="analysis.ineffective.length" class="grid gap-2">
              <p class="text-xs text-muted-foreground">
                {{ t('bindings.ineffective', { n: analysis.ineffective.length }, analysis.ineffective.length) }}
              </p>
              <p class="flex flex-wrap gap-1 opacity-70">
                <Badge variant="gray" v-for="name in analysis.ineffective" :key="name" :title="name">
                  {{ permission(name) }}
                </Badge>
              </p>
            </div>
          </section>
          <Alert v-if="!analysis.effective.length || !analysis.writable || analysis.missing.length" variant="warning">
            <TriangleAlert />
            <AlertDescription>
              <template v-if="!analysis.effective.length">
                {{ t('bindings.void') }}
              </template>
              <template v-else-if="!analysis.writable">
                {{ t('bindings.denied') }}
              </template>
              <template v-else>
                {{ t('bindings.exceeds', { names: analysis.missing.map(permission).join(t('ui.comma')) }) }}
              </template>
            </AlertDescription>
          </Alert>
        </template>

        <DialogFooter>
          <DialogClose as-child>
            <Button type="button" variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="submit" :disabled="!ready || isPending">
            {{ t('bindings.bind') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogScrollContent>
  </Dialog>
</template>
