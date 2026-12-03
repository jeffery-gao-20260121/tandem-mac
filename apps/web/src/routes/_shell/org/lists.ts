import { ListsSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org/lists')({
  validateSearch: ListsSearch,
  search: { middlewares: [stripSearchParams(ListsSearch.parse({}))] },
  staticData: { title: 'shell.pages.org.lists' },
})
