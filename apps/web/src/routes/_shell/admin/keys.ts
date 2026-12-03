import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/keys')({ staticData: { title: 'shell.pages.admin.keys', access: { permission: 'iam.keys.write', anchors: ['organization'] } } })
