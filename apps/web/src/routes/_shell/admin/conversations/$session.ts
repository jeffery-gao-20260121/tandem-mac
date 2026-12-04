import { getGetConversationQueryOptions } from '@tandem/queries/api'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/conversations/$session')({
  loader: ({ context, params }) => {
    void context.queryClient.prefetchQuery(getGetConversationQueryOptions(encodeURIComponent(params.session)))
  },
})
