import { NextSearch } from '@tandem/models'
import { createFileRoute, redirect, stripSearchParams } from '@tanstack/vue-router'
import { session } from '../utils'

export const Route = createFileRoute('/organizations')({
  validateSearch: NextSearch,
  search: { middlewares: [stripSearchParams(NextSearch.parse({}))] },
  beforeLoad: async ({ context, location }) => {
    const { me } = await session(context.queryClient, location)
    if (me.organization) throw redirect({ to: '/' })
    if (me.admin) throw redirect({ to: '/system' })
    if (!me.organizations.length) throw redirect({ to: '/pending' })
  },
  staticData: { title: 'chooser.title' },
})
