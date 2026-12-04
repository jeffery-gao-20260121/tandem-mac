import { DeviceSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/device')({
  validateSearch: DeviceSearch,
  search: { middlewares: [stripSearchParams(DeviceSearch.parse({}))] },
  staticData: { area: 'me', title: 'shell.pages.me.device' },
})
