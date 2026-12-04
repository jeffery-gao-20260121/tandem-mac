import type { Token } from '@tandem/models/api'
import { outdated, recent } from '@tandem/common'
import { useGetMe, useGetMyConfig, useListMyTokens } from '@tandem/queries/api'
import { computed } from 'vue'

const moment = (value: string | null) => (value ? new Date(value).getTime() : 0)

export function usePlugin() {
  const { data: me } = useGetMe()
  const member = computed(() => !!me.value?.member)
  const { data: list, isPending, error } = useListMyTokens({ limit: 200 }, { query: { enabled: member } })
  const { data: config } = useGetMyConfig({ query: { enabled: member } })

  const pending = computed(() => member.value && isPending.value)
  const tokens = computed(() => list.value?.items)
  const token = computed(() =>
    (tokens.value ?? [])
      .filter((item) => !item.revoked_at)
      .sort((a, b) => moment(b.seen_at) - moment(a.seen_at) || moment(b.created_at) - moment(a.created_at))
      .at(0),
  )
  const state = computed(() => {
    if (!token.value) return 'unbound'
    if (!token.value.seen_at) return 'pending'
    return recent(token.value.seen_at) ? 'normal' : 'stale'
  })
  const old = (item: Pick<Token, 'plugin_version'>) => !!config.value && !!item.plugin_version && outdated(item.plugin_version, config.value.min_plugin_version)

  return { tokens, isPending: pending, error, config, token, state, old }
}
