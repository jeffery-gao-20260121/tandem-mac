import { prefetchCollection } from '@tandem/composables'
import { createFileRoute } from '@tanstack/vue-router'
import { exclusions } from '../../../utils'

export const Route = createFileRoute('/_shell/system/exclusions')({
  loader: ({ context }) => {
    void prefetchCollection(context.queryClient, exclusions)
  },
  staticData: { title: 'shell.pages.system.exclusions' },
})
