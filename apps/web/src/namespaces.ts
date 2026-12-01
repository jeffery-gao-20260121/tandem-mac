import type { Assignment, Grant, Path, Policy, Prefix } from '@tandem/models'
import { within } from '@tandem/common'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

export const tree: Array<{ path: Path; direct: number }> = [
  { path: 'rd', direct: 1 },
  { path: 'rd/platform', direct: 4 },
  { path: 'rd/app', direct: 4 },
  { path: 'ops', direct: 5 },
  { path: 'product', direct: 4 },
  { path: 'success', direct: 5 },
  { path: 'sales', direct: 3 },
  { path: 'sales/global', direct: 2 },
  { path: 'legal', direct: 3 },
]

export const grants: Grant[] = [
  { prefix: '*', principal: 'user:chen.mo@example.com', role: 'admin' },
  { prefix: '*', principal: 'user:xu.ting@example.com', role: 'read' },
  { prefix: '*', principal: 'namespace:ops', role: 'read' },
  { prefix: 'rd', principal: 'user:zhou.min@example.com', role: 'admin' },
  { prefix: 'rd/platform', principal: 'user:wang.lei@example.com', role: 'write' },
  { prefix: 'sales', principal: 'user:deng.tao@example.com', role: 'read' },
]

export const policies: Array<Policy & { prefix: Prefix }> = [
  { prefix: '*', key: 'content_upload', value: true },
  { prefix: '*', key: 'capture_images', value: true },
  { prefix: '*', key: 'max_chars', value: 20000 },
  { prefix: '*', key: 'min_plugin_version', value: '0.1.0' },
  { prefix: '*', key: 'report_timezone', value: 'Asia/Shanghai' },
  { prefix: '*', key: 'heavy_user_ratio', value: 0.2 },
  { prefix: '*', key: 'low_usage_turns', value: 5 },
  { prefix: 'legal', key: 'content_upload', value: false },
  { prefix: 'sales/global', key: 'report_timezone', value: 'America/Los_Angeles' },
  { prefix: 'rd/platform', key: 'min_plugin_version', value: '0.1.1' },
]

export const scope = (value: string): Prefix => value || '*'
export const depth = (prefix: Prefix) => (prefix === '*' ? 0 : prefix.split('/').length)
export const parent = (path: Path): Prefix => path.split('/').slice(0, -1).join('/') || '*'
export const lineage = (path: Path) => path.split('/').map((_segment, index, segments) => segments.slice(0, index + 1).join('/'))
export const children = (prefix: Prefix) => tree.filter((item) => parent(item.path) === prefix)
export const headcount = (prefix: Prefix) => tree.filter((item) => within(item.path, prefix)).reduce((sum, item) => sum + item.direct, 0)

const relations = { self: 0, ancestor: 1, descendant: 2 }

export const assignments = (prefix: Prefix) =>
  grants
    .flatMap((grant): Assignment[] => {
      if (grant.prefix === prefix) return [{ ...grant, relation: 'self' }]
      if (within(prefix, grant.prefix)) return [{ ...grant, relation: 'ancestor' }]
      if (within(grant.prefix, prefix)) return [{ ...grant, relation: 'descendant' }]
      return []
    })
    .sort((a, b) => relations[a.relation] - relations[b.relation])

export const effective = (prefix: Prefix) =>
  policies
    .filter((fallback) => fallback.prefix === '*')
    .map((fallback) => policies.filter((item) => item.key === fallback.key && within(prefix, item.prefix)).sort((a, b) => depth(b.prefix) - depth(a.prefix))[0] ?? fallback)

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
