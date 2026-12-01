import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/pending')({ staticData: { title: 'auth.pending' } })
