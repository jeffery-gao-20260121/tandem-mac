import type { Option } from '@tandem/components'
import { flatten, nest } from '@tandem/common'

interface Branch {
  path: string
  parent: string | null
  name: string
}

export const branches = (units: Branch[]): Option[] =>
  flatten(nest(units, (a, b) => a.name.localeCompare(b.name))).map(({ node, depth }) => ({ value: node.path, label: node.name, detail: node.path, depth }))
