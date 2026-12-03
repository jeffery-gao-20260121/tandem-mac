import { createFileRoute, redirect } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/system/')({
  beforeLoad: () => {
    throw redirect({ to: '/system/organizations' })
  },
})
