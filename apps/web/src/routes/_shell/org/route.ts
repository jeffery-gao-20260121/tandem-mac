import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/org')({ staticData: { area: 'org', access: { permission: 'tandem.reports.read' } } })
