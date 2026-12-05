import { createFileRoute } from '@tanstack/vue-router'
import { conversation } from '../../../../utils'

export const Route = createFileRoute('/_shell/admin/conversations/$session')({
  loader: ({ context, params }) => {
    void context.queryClient.prefetchQuery(conversation(params.session))
  },
})
