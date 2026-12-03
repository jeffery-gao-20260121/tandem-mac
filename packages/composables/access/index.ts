import type { Requirement } from '@tandem/common'
import { holds } from '@tandem/common'
import { useGetMe, useGetMyPermissions } from '@tandem/queries/api'
import { computed } from 'vue'

export function useAccess() {
  const { data: me } = useGetMe()
  const { data } = useGetMyPermissions({ query: { enabled: computed(() => !!me.value?.organization) } })
  return (requirement: Requirement) => !!data.value && holds(data.value.permissions, requirement)
}
