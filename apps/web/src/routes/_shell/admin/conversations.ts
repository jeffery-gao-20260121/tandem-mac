import { ConversationsSearch } from '@tandem/models'
import { getListConversationMembersQueryOptions } from '@tandem/queries/api'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/conversations')({
  validateSearch: ConversationsSearch,
  search: { middlewares: [stripSearchParams(ConversationsSearch.parse({}))] },
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListConversationMembersQueryOptions({ limit: 200 }))
  },
  staticData: { title: 'shell.pages.admin.conversations', access: { permission: 'tandem.conversations.read' } },
})
