import type { Bar } from '@tandem/components'

export function counted(parts: Bar[], format: (value: number) => string, other?: string, keep = 2): Bar[] {
  const kept = other && parts.length > keep + 1 ? [...parts.slice(0, keep), { label: other, value: parts.slice(keep).reduce((sum, part) => sum + (part.value ?? 0), 0), color: parts[keep]?.color }] : parts
  return kept.map((part) => ({ ...part, detail: part.detail ?? format(part.value ?? 0) }))
}
