import { getListSystemKeysQueryOptions } from '@tandem/queries/api'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/system/keys')({
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListSystemKeysQueryOptions({ limit: 200 }))
  },
  staticData: { title: 'shell.pages.system.keys' },
})
