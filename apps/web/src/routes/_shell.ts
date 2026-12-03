import { createFileRoute, redirect } from '@tanstack/vue-router'
import { permits, session } from '../utils'

export const Route = createFileRoute('/_shell')({
  beforeLoad: async ({ context, location, matches }) => {
    const { me, permissions } = await session(context.queryClient, location)
    if (!me.admin && !me.organizations.length) throw redirect({ to: '/pending' })
    if (matches.every((match) => permits(me, permissions, match.staticData))) return { me }
    if (!me.admin && !me.organization) throw redirect({ to: '/organizations', search: { next: location.href } })
    throw redirect({ to: '/' })
  },
})
