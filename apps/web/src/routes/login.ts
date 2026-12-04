import { LoginSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'
import { oidc } from '../utils'

export const Route = createFileRoute('/login')({
  validateSearch: LoginSearch,
  search: { middlewares: [stripSearchParams(LoginSearch.parse({}))] },
  loader: ({ context }) => oidc(context.queryClient),
  staticData: { title: 'login.title' },
})
