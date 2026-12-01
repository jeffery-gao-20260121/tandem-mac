import { createFileRoute, redirect } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/')({
  beforeLoad: () => {
    throw redirect({ to: '/admin/namespaces' })
  },
})
