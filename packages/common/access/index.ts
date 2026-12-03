import type { Access } from '@tandem/models/api'
import { within } from '../units'

export interface Requirement {
  permission: string
  anchors?: string[]
}

export const parse = (scope: string) => {
  const index = scope.indexOf(':')
  return index < 0 ? { type: scope, value: '' } : { type: scope.slice(0, index), value: scope.slice(index + 1) }
}

export const scopes = (permissions: Access[], permission: string) => permissions.find((item) => item.permission === permission)?.scopes ?? []

export function covers(scope: string, anchor: string) {
  if (scope === 'organization' || scope === anchor) return true
  const held = parse(scope)
  const target = parse(anchor)
  return held.type === 'unit' && target.type === 'unit' && held.value !== '' && within(target.value, held.value)
}

export const holds = (permissions: Access[], requirement: Requirement) =>
  scopes(permissions, requirement.permission).some((scope) => (requirement.anchors ? requirement.anchors.some((anchor) => covers(scope, anchor)) : scope !== 'self'))

export const anchors = (node: string, unit?: string | null) => (unit ? [node, `unit:${unit}`] : [node])
