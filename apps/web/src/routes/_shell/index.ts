import { createFileRoute, redirect } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/')({
  beforeLoad: ({ context }) => {
    if (context.me.organization) throw redirect({ to: '/me' })
    throw redirect({ to: context.me.admin ? '/system' : '/organizations' })
  },
})
