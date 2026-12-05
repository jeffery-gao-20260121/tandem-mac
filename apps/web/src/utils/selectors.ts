export interface Field {
  key: string
  label: string
  length: number
}

export const trimmed = (selector: Record<string, string>) => Object.fromEntries(Object.entries(selector).map(([key, pattern]) => [key, pattern.trim()]))

export const complete = (selector: Record<string, string>, fields: Field[]) =>
  Object.keys(selector).length > 0 && Object.entries(trimmed(selector)).every(([key, pattern]) => pattern && pattern.length <= (fields.find((field) => field.key === key)?.length ?? 0))
