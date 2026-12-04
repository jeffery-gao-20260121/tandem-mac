<script setup lang="ts">
import type { Member } from '@tandem/models/api'
import { Plus, X } from '@lucide/vue'
import { Picker } from '@tandem/components'
import { useAccess, useOptions } from '@tandem/composables'
import { MemberInput, NewMember } from '@tandem/models/api'
import { useCreateMember, useListMembers, useListUnits, useUpdateMember } from '@tandem/queries/api'
import { Button } from '@tandem/shadcn/components/button'
import { Dialog, DialogClose, DialogDescription, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@tandem/shadcn/components/dialog'
import { Field, FieldContent, FieldDescription, FieldError, FieldGroup, FieldLabel, FieldLegend, FieldSet } from '@tandem/shadcn/components/field'
import { Input } from '@tandem/shadcn/components/input'
import { Switch } from '@tandem/shadcn/components/switch'
import { ToggleGroup, ToggleGroupItem } from '@tandem/shadcn/components/toggle-group'
import { useForm } from '@tanstack/vue-form'
import { computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { branches, zones } from '../../../../utils'

const props = withDefaults(defineProps<{ member?: Member }>(), { member: undefined })

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const allows = useAccess()

const { data: units } = useListUnits({ query: { enabled: computed(() => allows({ permission: 'iam.units.read' })) } })
const { data: members } = useListMembers(() => ({ status: ['active' as const], limit: 200 }), { query: { enabled: computed(() => allows({ permission: 'iam.members.read' })) } })
const { mutate: create, isPending: creating } = useCreateMember()
const { mutate: update, isPending: updating } = useUpdateMember()
const isPending = computed(() => creating.value || updating.value)

const address = NewMember.shape.email
const accounts = useOptions('account', MemberInput.shape.account.unwrap().options)
const places = computed(() => [{ value: '', label: t('ui.unassigned') }, ...(units.value ? branches(units.value) : props.member?.unit ? [{ value: props.member.unit, label: props.member.unit }] : [])])
const managers = computed(() => [
  { value: '', label: t('members.nobody') },
  ...(members.value?.items ?? []).filter((item) => item.id !== props.member?.id).map((item) => ({ value: item.id, label: item.name, detail: item.email })),
])
const timezones = computed(() => [{ value: '', label: t('members.zone') }, ...zones()])
const synced = computed(() => props.member?.source === 'synced')

const draft = (member?: Member) => ({
  email: member?.email ?? '',
  name: member?.name ?? '',
  unit: member?.unit ?? '',
  manager: member?.manager ?? '',
  timezone: member?.timezone ?? '',
  account: member?.account ?? 'none',
  active: (member?.status ?? 'active') === 'active',
  attributes: Object.entries(member?.attributes ?? {}).map(([key, value]) => ({ key, value })),
})

const form = useForm({
  defaultValues: draft(props.member),
  onSubmit: ({ value }) => {
    const data: MemberInput = {
      name: value.name.trim(),
      unit: value.unit || undefined,
      manager: value.manager || undefined,
      timezone: value.timezone || undefined,
      account: value.account,
      status: value.active ? 'active' : 'inactive',
      attributes: Object.fromEntries(value.attributes.filter((item) => item.key.trim()).map((item) => [item.key.trim(), item.value])),
    }
    const done = { onSuccess: () => (open.value = false) }
    if (props.member) update({ member: props.member.id, data }, done)
    else create({ data: { ...data, email: value.email } }, done)
  },
})

watch(open, (value) => {
  if (value) form.reset(draft(props.member))
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogScrollContent class="sm:max-w-xl">
      <form class="grid gap-6" @submit.prevent="form.handleSubmit">
        <DialogHeader>
          <DialogTitle>{{ member ? t('members.edit') : t('members.create') }}</DialogTitle>
          <DialogDescription>{{ synced ? t('members.synced') : (member?.email ?? t('members.scope')) }}</DialogDescription>
        </DialogHeader>
        <FieldGroup class="grid gap-5 sm:grid-cols-2">
          <form.Field v-if="!member" v-slot="{ field }" name="email" :validators="{ onChange: address }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('term.email') }}
              </FieldLabel>
              <Input
                :id="field.name"
                type="email"
                :model-value="field.state.value"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(String(value).trim().toLowerCase())"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('ui.email') }}
              </FieldError>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="name" :validators="{ onChange: MemberInput.shape.name }">
            <Field :data-invalid="!field.state.meta.isValid">
              <FieldLabel :for="field.name">
                {{ t('members.name') }}
              </FieldLabel>
              <Input
                :id="field.name"
                :disabled="synced"
                :model-value="field.state.value"
                :aria-invalid="!field.state.meta.isValid"
                @update:model-value="(value) => field.handleChange(String(value))"
                @blur="field.handleBlur"
              />
              <FieldError v-if="!field.state.meta.isValid">
                {{ t('ui.required') }}
              </FieldError>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="unit">
            <Field>
              <FieldLabel>{{ t('term.unit') }}</FieldLabel>
              <Picker class="w-full" :model-value="field.state.value" :options="places" :label="t('members.place')" @update:model-value="field.handleChange" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="manager">
            <Field>
              <FieldLabel>{{ t('term.manager') }}</FieldLabel>
              <Picker class="w-full" :model-value="field.state.value" :options="managers" :label="t('members.manager')" @update:model-value="field.handleChange" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="timezone">
            <Field>
              <FieldLabel>{{ t('term.timezone') }}</FieldLabel>
              <Picker class="w-full" :model-value="field.state.value" :options="timezones" :label="t('members.zone')" @update:model-value="field.handleChange" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="account">
            <Field>
              <FieldLabel>{{ t('term.account') }}</FieldLabel>
              <div>
                <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="field.state.value" :aria-label="t('term.account')" @update:model-value="(value) => value && field.handleChange(value as typeof field.state.value)">
                  <ToggleGroupItem v-for="option in accounts" :key="option.value" :value="option.value">
                    {{ option.label }}
                  </ToggleGroupItem>
                </ToggleGroup>
              </div>
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="active">
            <Field orientation="horizontal" class="sm:col-span-2">
              <FieldContent>
                <FieldLabel :for="field.name">
                  {{ t('membership.active') }}
                </FieldLabel>
                <FieldDescription>{{ t('members.deactivate') }}</FieldDescription>
              </FieldContent>
              <Switch :id="field.name" :disabled="synced" :model-value="field.state.value" @update:model-value="field.handleChange" />
            </Field>
          </form.Field>
          <form.Field v-slot="{ field }" name="attributes">
            <FieldSet class="sm:col-span-2">
              <FieldLegend variant="label">
                {{ t('members.attributes') }}
              </FieldLegend>
              <FieldDescription>{{ t('members.extension') }}</FieldDescription>
              <div class="grid gap-2">
                <div v-for="(item, index) in field.state.value" :key="index" class="flex items-center gap-2">
                  <Input
                    class="h-8 font-mono"
                    maxlength="64"
                    :model-value="item.key"
                    :placeholder="t('members.key')"
                    :aria-label="t('members.key')"
                    @update:model-value="(value) => field.handleChange(field.state.value.map((entry, position) => (position === index ? { ...entry, key: String(value) } : entry)))"
                  />
                  <Input
                    class="h-8"
                    maxlength="256"
                    :model-value="item.value"
                    :placeholder="t('term.value')"
                    :aria-label="t('term.value')"
                    @update:model-value="(value) => field.handleChange(field.state.value.map((entry, position) => (position === index ? { ...entry, value: String(value) } : entry)))"
                  />
                  <Button type="button" variant="ghost" size="icon-sm" :aria-label="t('ui.remove')" @click="field.handleChange(field.state.value.filter((_entry, position) => position !== index))">
                    <X />
                  </Button>
                </div>
                <Button v-if="field.state.value.length < 50" type="button" variant="outline" size="sm" class="w-fit font-normal" @click="field.handleChange([...field.state.value, { key: '', value: '' }])">
                  <Plus class="text-muted-foreground" />
                  {{ t('members.attribute') }}
                </Button>
              </div>
            </FieldSet>
          </form.Field>
        </FieldGroup>
        <DialogFooter>
          <DialogClose as-child>
            <Button type="button" variant="outline">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="submit" :disabled="isPending">
            {{ member ? t('ui.save') : t('ui.create') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogScrollContent>
  </Dialog>
</template>
