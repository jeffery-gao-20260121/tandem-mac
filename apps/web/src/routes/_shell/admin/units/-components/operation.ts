import type { Unit } from '@tandem/models/api'

export type Operation = { kind: 'create'; parent: string } | { kind: 'edit' | 'move' | 'remove'; unit: Unit }
