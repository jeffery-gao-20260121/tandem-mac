import type { Role } from '@tandem/models/api'
import { useAccess } from '@tandem/composables'
import { useGetMe, useGetRegistry, useListRoles } from '@tandem/queries/api'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

export function useRegistry() {
  const { t, te, n } = useI18n()
  const allows = useAccess()
  const { data: me } = useGetMe()

  const { data: registry } = useGetRegistry({ query: { enabled: computed(() => !!me.value), staleTime: Number.POSITIVE_INFINITY } })
  const { data: list } = useListRoles({ limit: 200 }, { query: { enabled: computed(() => allows({ permission: 'iam.roles.read' })) } })

  const roles = computed(() => list.value?.items)
  const named = (key: string, fallback: string) => (te(key) ? t(key) : fallback)
  const settings = computed(() => new Map((registry.value?.settings ?? []).map((item) => [item.key, item])))
  const custom = computed(() => new Map((roles.value ?? []).filter((role) => !role.predefined).map((role) => [role.slug, role.name])))

  const permission = (name: string) => named(`permission.${name}`, name)
  const setting = (key: string) => named(`setting.${key}`, key)
  const label = (key: string) => named(`label.${key}`, key)
  const role = (slug: string) => custom.value.get(slug) ?? named(`role.${slug}`, slug)
  const title = (item: Pick<Role, 'slug' | 'name' | 'predefined'>) => (item.predefined ? named(`role.${item.slug}`, item.slug) : item.name)

  function value(key: string, raw: unknown) {
    if (typeof raw === 'boolean') return t(raw ? 'ui.on' : 'ui.off')
    if (typeof raw === 'number') return settings.value.get(key)?.type === 'integer' ? n(raw, 'integer') : n(raw)
    return String(raw ?? '—')
  }

  return { registry, roles, settings, named, permission, setting, label, role, title, value }
}
