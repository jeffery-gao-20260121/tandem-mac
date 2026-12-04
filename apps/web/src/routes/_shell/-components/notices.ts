import { useAccess } from '@tandem/composables'
import { useGetMe, useListAdminDeletions, useListAdminSilences, useListReceivedShares, useListSentShares } from '@tandem/queries/api'
import { computed } from 'vue'

const page = <T>(data?: { items: T[]; total: number }) => ({ items: data?.items ?? [], total: data?.total ?? 0 })

export function useNotices() {
  const { data: me } = useGetMe()
  const allows = useAccess()
  const member = computed(() => !!me.value?.member)

  const { data: received } = useListReceivedShares({ state: ['unread'] }, { query: { enabled: member } })
  const { data: sent } = useListSentShares({ limit: 1 }, { query: { enabled: member } })
  const { data: deletions } = useListAdminDeletions({ status: ['pending'] }, { query: { enabled: computed(() => allows({ permission: 'tandem.deletions.read' })) } })
  const { data: silences } = useListAdminSilences({ sort: '-detected_at' }, { query: { enabled: computed(() => allows({ permission: 'tandem.silences.read' })) } })

  return computed(() => ({
    shared: Object.values(received.value?.facets.state ?? {}).some(Boolean) || !!sent.value?.total,
    unread: page(received.value),
    pending: page(deletions.value),
    silent: page(silences.value),
  }))
}
