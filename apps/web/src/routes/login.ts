import { LoginSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/login')({
  validateSearch: LoginSearch,
  search: { middlewares: [stripSearchParams(LoginSearch.parse({}))] },
  staticData: { title: 'login.title' },
})
