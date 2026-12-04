import type { Switch } from '@tandem/models/api'
import { reset } from '@tandem/queries'
import { getGetMeQueryKey, useGetMe, useLeaveOrganization, useLogout, useSwitchOrganization } from '@tandem/queries/api'
import { useQueryClient } from '@tanstack/vue-query'
import { useNavigate, useRouter } from '@tanstack/vue-router'
import { createGlobalState } from '@vueuse/core'
import { computed, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'

export function useSignOut() {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  return useLogout({
    mutation: {
      onMutate: () => queryClient.removeQueries(),
      onSuccess: () => navigate({ to: '/login', reloadDocument: true }),
    },
  })
}

export function useOrganization() {
  const queryClient = useQueryClient()
  const router = useRouter()
  const { mutate: switching, isPending: entering } = useSwitchOrganization({ mutation: { meta: { invalidate: false }, onSuccess: (me) => reset(queryClient, me).then(() => router.invalidate()) } })
  const { mutate: leaving } = useLeaveOrganization({
    mutation: {
      meta: { invalidate: false },
      onSuccess: (me) => {
        queryClient.setQueryData(getGetMeQueryKey(), me)
        return router.navigate({ to: me.admin ? '/system' : '/organizations' }).then(() => reset(queryClient, me))
      },
    },
  })
  return { enter: (data: Switch, options?: { onSuccess?: () => void }) => switching({ data }, options), leave: () => leaving(), entering }
}

export const useImpersonation = createGlobalState(() => {
  const target = shallowRef<Switch>()
  return { target, impersonate: (next: Switch) => (target.value = next), close: () => (target.value = undefined) }
})

export function useIdentity() {
  const { t } = useI18n()
  const { data: me } = useGetMe()
  const impersonating = computed(() => !!me.value?.admin && !!me.value.member)
  const name = computed(() => me.value?.member?.name ?? (me.value?.admin ? t('shell.admin') : (me.value?.email ?? '')))
  const email = computed(() => me.value?.member?.email ?? me.value?.email ?? undefined)
  const initials = computed(() => name.value.split(/\s+/).map((word) => [...word][0]).join('').slice(0, 2).toUpperCase())
  return { me, name, email, initials, impersonating }
}
