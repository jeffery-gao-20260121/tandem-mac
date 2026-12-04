import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/conversations')({ staticData: { title: 'shell.pages.admin.conversations', access: { permission: 'tandem.conversations.read' } } })
