import { UnitsSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/units/')({
  validateSearch: UnitsSearch,
  search: { middlewares: [stripSearchParams(UnitsSearch.parse({}))] },
})
