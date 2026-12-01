import type { Role } from '@tandem/models'
import { can } from '@tandem/common'
import { me } from '@tandem/queries'
import { useQuery } from '@tanstack/vue-query'

export function useAccess() {
  const { data: user } = useQuery(me.user())
  return {
    user,
    can: (need: Role, path?: string) => !!user.value && can(user.value.grants, need, path),
  }
}
