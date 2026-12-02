import type { Policy, Prefix } from '@tandem/models'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { lineage, tree } from '../utils'

export function useNamespaces() {
  const { t, n } = useI18n()
  const name = (prefix: Prefix) => (prefix === '*' ? t('scope.all') : t(`sample.namespaces.${prefix.split('/').at(-1)}`))
  const trail = (prefix: Prefix) => (prefix === '*' ? name(prefix) : lineage(prefix).map(name).join(' › '))
  const options = computed(() => [{ value: '', label: name('*') }, ...tree.map((item) => ({ value: item.path, label: trail(item.path) }))])
  const format = (policy: Policy) => {
    if (typeof policy.value === 'boolean') return t(policy.value ? 'ui.on' : 'ui.off')
    if (policy.key === 'heavy_user_ratio') return n(policy.value, 'percent')
    if (typeof policy.value === 'number') return n(policy.value, 'integer')
    return policy.value
  }
  return { name, trail, options, format }
}
