import { getListIamKeysQueryOptions } from '@tandem/queries/api'
import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/keys')({
  loader: ({ context }) => {
    void context.queryClient.prefetchQuery(getListIamKeysQueryOptions({ limit: 200 }))
  },
  staticData: { title: 'shell.pages.admin.keys', access: { permission: 'iam.keys.write', anchors: ['organization'] } },
})
