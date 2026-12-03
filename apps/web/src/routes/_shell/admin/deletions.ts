import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/deletions')({ staticData: { title: 'shell.pages.admin.deletions', access: { permission: 'tandem.deletions.read' } } })
