<script setup lang="ts">
import type { Setting } from '@tandem/models/api'
import { Undo2 } from '@lucide/vue'
import { check } from '@tandem/common'
import { Confirm, Panel } from '@tandem/components'
import { usePlaceholder } from '@tandem/composables'
import { useListSettings, useResetSetting, useSetSetting } from '@tandem/queries/api'
import { Badge } from '@tandem/shadcn/components/badge'
import { Button } from '@tandem/shadcn/components/button'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { useNames, useRegistry } from '../../../../composables'
import SettingField from './SettingField.vue'

const props = defineProps<{ node: string; writable: boolean }>()

const { t, te } = useI18n()
const { settings: types, setting, value: format } = useRegistry()
const { scope } = useNames()

const { data, isPending, error } = useListSettings(() => ({ node: props.node }))
const { mutateAsync: assign } = useSetSetting()
const { mutateAsync: restore } = useResetSetting()

const placeholder = usePlaceholder({ isPending, error }, () => t('ui.empty'))

const draft = ref<Record<string, unknown>>({})
const cleared = ref<string[]>([])
const confirming = ref(false)
const saving = ref(false)

const own = (item: Setting) => item.origin === props.node
const items = computed(() => data.value ?? [])
const sections = computed(() => {
  const present = new Map(items.value.map((item) => [item.key, item]))
  return [...types.value.values()].reduce<Array<{ category: string; items: Setting[] }>>((list, type) => {
    const item = present.get(type.key)
    if (!item) return list
    const section = list.find((entry) => entry.category === type.category)
    if (section) section.items.push(item)
    else list.push({ category: type.category, items: [item] })
    return list
  }, [])
})
const current = (item: Setting) => (item.key in draft.value ? draft.value[item.key] : item.value)

const changes = computed(() =>
  items.value.flatMap((item) => {
    if (cleared.value.includes(item.key)) return [{ key: item.key, from: item.value, to: undefined }]
    const next = current(item)
    return next === item.value ? [] : [{ key: item.key, from: item.value, to: next }]
  }),
)
const changed = (key: string) => changes.value.some((change) => change.key === key)
const invalid = (key: string) => {
  const type = types.value.get(key)
  const change = changes.value.find((item) => item.key === key)
  return !!type && !!change && change.to !== undefined && !check(type, change.to)
}
const valid = computed(() => changes.value.every((change) => !invalid(change.key)))

function origin(item: Setting) {
  if (own(item)) return t('settings.own')
  return item.origin === null ? t('settings.default') : t('settings.inherited', { node: scope(item.origin) })
}

function hint(key: string) {
  const type = types.value.get(key)
  if (!type) return ''
  return [
    ...(type.minimum === null ? [] : [t(type.exclusive_minimum ? 'settings.above' : 'settings.minimum', { value: format(key, type.minimum) })]),
    ...(type.maximum === null ? [] : [t('settings.maximum', { value: format(key, type.maximum) })]),
    ...(type.type === 'version' ? [t('settings.version')] : []),
    ...(te(`settings.notes.${key}`) ? [t(`settings.notes.${key}`)] : []),
    t('settings.fallback', { value: format(key, type.default) }),
  ].join(' · ')
}

function update(key: string, value: unknown) {
  draft.value = { ...draft.value, [key]: value }
  cleared.value = cleared.value.filter((item) => item !== key)
}

function discard(key?: string) {
  draft.value = key === undefined ? {} : Object.fromEntries(Object.entries(draft.value).filter(([item]) => item !== key))
  cleared.value = key === undefined ? [] : cleared.value.filter((item) => item !== key)
}

async function save() {
  saving.value = true
  const node = props.node
  const results = await Promise.allSettled(
    changes.value.map((change) => (change.to === undefined ? restore({ key: change.key, params: { node } }) : assign({ key: change.key, data: { value: change.to }, params: { node } }))),
  )
  saving.value = false
  if (results.every((result) => result.status === 'fulfilled')) {
    discard()
    toast.success(t('settings.saved'))
  }
}

watch(() => props.node, () => discard())
</script>

<template>
  <div class="flex flex-col gap-4">
    <Panel v-if="!sections.length" :title="t('term.settings')" :message="placeholder" />
    <Panel v-for="section in sections" :key="section.category" :title="t(`category.${section.category}`)" :description="t(`settings.categories.${section.category}`)" flush>
      <ul class="divide-y">
        <li
          v-for="item in section.items"
          :key="item.key"
          class="grid items-center gap-x-8 gap-y-2 px-5 py-3 md:grid-cols-2"
          :class="{ 'bg-primary/4 shadow-[inset_3px_0_0_var(--primary)]': own(item) }"
        >
          <div class="min-w-0">
            <p class="flex flex-wrap items-center gap-2 font-medium" :title="item.key">
              {{ setting(item.key) }}
              <Badge v-if="cleared.includes(item.key)" variant="blue">
                {{ t('settings.restoring') }}
              </Badge>
              <Badge v-else-if="changed(item.key)" variant="blue">
                {{ t('settings.changed') }}
              </Badge>
            </p>
            <p class="mt-0.5 text-xs text-muted-foreground">
              {{ hint(item.key) }}
            </p>
          </div>
          <div class="flex min-w-0 items-center gap-3">
            <div class="flex w-56 shrink-0 items-center">
              <SettingField
                v-if="writable && types.get(item.key)"
                :type="types.get(item.key)!"
                :label="setting(item.key)"
                :model-value="current(item)"
                :invalid="invalid(item.key)"
                :class="{ 'opacity-70': !own(item) && !changed(item.key) }"
                @update:model-value="(value) => update(item.key, value)"
              />
              <span v-else class="truncate" :class="own(item) ? 'font-semibold' : 'text-muted-foreground'">
                {{ format(item.key, item.value) }}
              </span>
            </div>
            <Badge :variant="own(item) ? 'orange' : item.origin === null ? 'gray' : 'blue'">
              {{ origin(item) }}
            </Badge>
            <Button v-if="writable && changed(item.key)" variant="ghost" size="xs" class="ml-auto font-normal text-muted-foreground" @click="discard(item.key)">
              <Undo2 />
              {{ t('ui.undo') }}
            </Button>
            <Button v-else-if="writable && own(item)" variant="ghost" size="xs" class="ml-auto font-normal text-muted-foreground" @click="cleared = [...cleared, item.key]">
              {{ t('settings.inherit') }}
            </Button>
          </div>
        </li>
      </ul>
    </Panel>

    <div v-if="writable && changes.length" class="sticky bottom-4 z-10 flex flex-wrap items-center justify-between gap-3 rounded-lg border bg-background/95 px-5 py-3 shadow-lg backdrop-blur">
      <span class="text-sm">{{ t('settings.unsaved', { n: changes.length }, changes.length) }}</span>
      <span class="flex items-center gap-2">
        <Button variant="outline" size="sm" class="font-normal" :disabled="saving" @click="discard()">
          {{ t('ui.discard') }}
        </Button>
        <Button size="sm" :disabled="!valid || saving" @click="confirming = true">
          {{ t('ui.save') }}
        </Button>
      </span>
    </div>

    <Confirm v-model:open="confirming" :title="t('settings.confirm')" :description="t('settings.effect')" :action="t('ui.save')" variant="default" @confirm="save">
      <ul class="grid gap-1.5">
        <li v-for="change in changes" :key="change.key" class="flex flex-wrap items-center gap-2">
          <span class="font-medium">{{ setting(change.key) }}</span>
          <span class="text-muted-foreground">{{ format(change.key, change.from) }} → {{ change.to === undefined ? t('settings.inherit') : format(change.key, change.to) }}</span>
        </li>
      </ul>
    </Confirm>
  </div>
</template>
