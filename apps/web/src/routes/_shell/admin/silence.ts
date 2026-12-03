import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/silence')({ staticData: { title: 'shell.pages.admin.silence', access: { permission: 'tandem.silences.read' } } })
