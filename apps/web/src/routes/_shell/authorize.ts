import { AuthorizeSearch } from '@tandem/models'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/authorize')({
  validateSearch: AuthorizeSearch,
  staticData: { area: 'me', title: 'shell.pages.me.authorize' },
})
