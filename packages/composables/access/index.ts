import type { Requirement } from '@tandem/common'
import { holds } from '@tandem/common'
import { useGetMe } from '@tandem/queries/api'

export function useAccess() {
  const { data: me } = useGetMe()
  return (requirement: Requirement) => !!me.value && holds(me.value.permissions, requirement)
}
