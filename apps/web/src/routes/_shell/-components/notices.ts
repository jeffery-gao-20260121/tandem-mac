import { useAccess } from '@tandem/composables'
import { useGetMe, useListAdminDeletions, useListAdminSilences, useListReceivedShares, useListSentShares } from '@tandem/queries/api'
import { computed } from 'vue'

export function useNotices() {
  const { data: me } = useGetMe()
  const allows = useAccess()
  const member = computed(() => !!me.value?.member)

  const { data: received } = useListReceivedShares({ query: { enabled: member } })
  const { data: sent } = useListSentShares({ query: { enabled: member } })
  const { data: deletions } = useListAdminDeletions({ query: { enabled: computed(() => allows({ permission: 'tandem.deletions.read' })) } })
  const { data: silences } = useListAdminSilences({ query: { enabled: computed(() => allows({ permission: 'tandem.silences.read' })) } })

  return computed(() => ({
    shared: !!received.value?.length || !!sent.value?.length,
    unread: (received.value ?? []).filter((share) => !share.read_at),
    pending: (deletions.value ?? []).filter((deletion) => deletion.status === 'pending'),
    silent: silences.value ?? [],
  }))
}
