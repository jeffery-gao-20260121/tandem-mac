import { SharesSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/me/shares')({
  validateSearch: SharesSearch,
  search: { middlewares: [stripSearchParams(SharesSearch.parse({}))] },
  staticData: { title: 'shell.pages.me.shares' },
})
