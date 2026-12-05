import { useAccess } from '@tandem/composables'
import { useGetMe, useGetRegistry, useListRoles } from '@tandem/queries/api'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useGlossary } from './glossary'

export function useRegistry() {
  const { t, n } = useI18n()
  const glossary = useGlossary()
  const allows = useAccess()
  const { data: me } = useGetMe()

  const { data: registry } = useGetRegistry({ query: { enabled: computed(() => !!me.value), staleTime: Number.POSITIVE_INFINITY } })
  const { data: list } = useListRoles({ limit: 200 }, { query: { enabled: computed(() => allows({ permission: 'iam.roles.read' })) } })

  const roles = computed(() => list.value?.items)
  const settings = computed(() => new Map((registry.value?.settings ?? []).map((item) => [item.key, item])))
  const custom = computed(() => new Map((roles.value ?? []).filter((role) => !role.predefined).map((role) => [role.slug, role.name])))

  const role = (slug: string) => custom.value.get(slug) ?? glossary.named(`role.${slug}`, slug)

  function value(key: string, raw: unknown) {
    if (typeof raw === 'boolean') return t(raw ? 'ui.on' : 'ui.off')
    if (typeof raw === 'number') return settings.value.get(key)?.type === 'integer' ? n(raw, 'integer') : n(raw)
    return String(raw ?? '—')
  }

  return { registry, roles, settings, ...glossary, role, value }
}
