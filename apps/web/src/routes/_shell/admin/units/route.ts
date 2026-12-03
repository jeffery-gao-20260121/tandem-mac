import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/units')({ staticData: { title: 'shell.pages.admin.units', access: { permission: 'iam.units.read' } } })
