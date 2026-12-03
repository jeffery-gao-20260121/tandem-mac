import { SettingsSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/settings')({
  validateSearch: SettingsSearch,
  search: { middlewares: [stripSearchParams(SettingsSearch.parse({}))] },
  staticData: { title: 'shell.pages.admin.settings', access: { permission: 'iam.settings.read' } },
})
