import { createFileRoute, redirect } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/')({
  beforeLoad: () => {
    throw redirect({ to: '/me' })
  },
})
