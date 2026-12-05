import type { Role } from '@tandem/models/api'
import { useI18n } from 'vue-i18n'

export function useGlossary() {
  const { t, te } = useI18n()

  const named = (key: string, fallback: string) => (te(key) ? t(key) : fallback)
  const permission = (name: string) => named(`permission.${name}`, name)
  const setting = (key: string) => named(`setting.${key}`, key)
  const label = (key: string) => named(`label.${key}`, key)
  const title = (item: Pick<Role, 'slug' | 'name' | 'predefined'>) => (item.predefined ? named(`role.${item.slug}`, item.slug) : item.name)
  const describe = (selector: Record<string, string>) =>
    Object.entries(selector)
      .map(([key, pattern]) => `${label(key)} = ${pattern}`)
      .join(` ${t('ui.and')} `)

  return { named, permission, setting, label, title, describe }
}
