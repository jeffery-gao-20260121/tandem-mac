import { UnitSearch } from '@tandem/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/admin/units/$')({
  validateSearch: UnitSearch,
  search: { middlewares: [stripSearchParams(UnitSearch.parse({}))] },
})
