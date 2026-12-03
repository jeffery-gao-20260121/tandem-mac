import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/scim')({ staticData: { title: 'shell.pages.admin.scim', access: { permission: 'iam.keys.write', anchors: ['organization'] } } })
