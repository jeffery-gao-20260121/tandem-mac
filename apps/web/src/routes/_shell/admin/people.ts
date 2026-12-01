import { MembersSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/people')({
  validateSearch: MembersSearch,
  search: { middlewares: [stripSearchParams(MembersSearch.parse({}))] },
  staticData: { title: 'shell.pages.members' },
})
