import { TokensSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/tokens')({
  validateSearch: TokensSearch,
  search: { middlewares: [stripSearchParams(TokensSearch.parse({}))] },
  staticData: { title: 'shell.pages.admin.tokens', access: { permission: 'tandem.tokens.read' } },
})
