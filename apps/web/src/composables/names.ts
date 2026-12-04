import { leaf, lineage, parse } from '@tandem/common'
import { useAccess } from '@tandem/composables'
import { useListProjects, useListReportScopes, useListUnits } from '@tandem/queries/api'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

export function useNames() {
  const { t } = useI18n()
  const allows = useAccess()

  const { data: tree } = useListUnits({ query: { enabled: computed(() => allows({ permission: 'iam.units.read' })) } })
  const { data: catalog } = useListProjects({ limit: 200 }, { query: { enabled: computed(() => allows({ permission: 'iam.projects.read' })) } })
  const { data: options } = useListReportScopes({ query: { enabled: computed(() => allows({ permission: 'tandem.reports.read' })) } })

  const units = computed(() => new Map([...(options.value?.units ?? []), ...(tree.value ?? [])].map((item) => [item.path, item.name])))
  const projects = computed(() => new Map([...(options.value?.filters ?? []), ...(catalog.value?.items ?? [])].map((item) => [item.slug, item.name])))

  const unit = (path: string | null) => (path === null ? t('ui.unassigned') : (units.value.get(path) ?? leaf(path)))
  const trail = (path: string | null) => (path === null ? unit(path) : lineage(path).map(unit).join(' › '))
  const project = (slug: string | null) => (slug === null ? t('ui.unattributed') : (projects.value.get(slug) ?? slug))

  function scope(value: string) {
    const { type, value: object } = parse(value)
    if (type === 'unit' && object) return unit(object)
    if (type === 'project' && object) return project(object)
    return t(`scope.${type}`)
  }

  return { unit, trail, project, scope }
}
