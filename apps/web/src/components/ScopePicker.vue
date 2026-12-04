<script setup lang="ts">
import type { Option } from '@tandem/components'
import type { Options } from '@tandem/models/api'
import { Picker } from '@tandem/components'
import { useAccess } from '@tandem/composables'
import { useListProjects, useListUnits } from '@tandem/queries/api'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRegistry } from '../composables'
import { branches } from '../utils'

const props = withDefaults(defineProps<{ label: string; types?: string[]; relative?: boolean; choices?: Options }>(), { types: undefined, relative: false, choices: undefined })

const model = defineModel<string>({ required: true })

const { t } = useI18n()
const allows = useAccess()
const { registry } = useRegistry()

const listed = computed(() => !props.choices)
const { data: units } = useListUnits({ query: { enabled: computed(() => listed.value && allows({ permission: 'iam.units.read' })) } })
const { data: projects } = useListProjects({ limit: 200 }, { query: { enabled: computed(() => listed.value && allows({ permission: 'iam.projects.read' })) } })

const allowed = (type: string) => !props.types || props.types.includes(type)
const project = (item: { slug: string; name: string }, archived: boolean): Option => ({ value: item.slug, label: item.name, detail: archived ? t('lifecycle.archived') : item.slug })

const sources = computed(() => {
  const choices = props.choices
  if (choices) {
    return {
      scopes: [...(choices.organization ? [{ name: 'organization', relative: false }] : []), ...(choices.reports ? [{ name: 'reports', relative: true }] : [])],
      objects: { unit: branches(choices.units), project: choices.projects.map((item) => project(item, item.archived_at !== null)) } as Record<string, Option[]>,
      types: [{ name: 'unit', object: 'unit' }, { name: 'project', object: 'project' }],
    }
  }
  const types = registry.value?.scopes ?? []
  return {
    scopes: types.filter((type) => (!type.object && !type.relative) || (type.relative && props.relative)),
    objects: { unit: branches(units.value ?? []), project: (projects.value?.items ?? []).map((item) => project(item, item.status === 'archived')) } as Record<string, Option[]>,
    types: types.flatMap((type) => (type.object ? [{ name: type.name, object: type.object }] : [])),
  }
})

const options = computed(() => {
  const { scopes, objects, types } = sources.value
  return [
    ...scopes.filter((type) => !type.relative && allowed(type.name)).map((type) => ({ value: type.name, label: t(`scope.${type.name}`) })),
    ...types.filter((type) => allowed(type.name)).flatMap((type) => (objects[type.object] ?? []).map((option) => ({ ...option, value: `${type.name}:${option.value}`, group: t(`object.${type.object}`) }))),
    ...scopes.filter((type) => type.relative && allowed(type.name)).map((type) => ({ value: type.name, label: t(`scope.${type.name}`), group: t('ui.relative') })),
  ]
})
</script>

<template>
  <Picker v-model="model" :options="options" :label="label" />
</template>
