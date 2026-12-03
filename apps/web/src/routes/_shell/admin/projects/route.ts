import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/projects')({ staticData: { title: 'shell.pages.admin.projects', access: { permission: 'iam.projects.read' } } })
