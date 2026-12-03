import { ConversationsSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/conversations')({
  validateSearch: ConversationsSearch,
  search: { middlewares: [stripSearchParams(ConversationsSearch.parse({}))] },
  staticData: { title: 'shell.pages.admin.conversations', access: { permission: 'tandem.conversations.read' } },
})
