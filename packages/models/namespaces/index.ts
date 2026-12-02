import { z } from 'zod'

export const Path = z.string().regex(/^[a-z0-9-]+(?:\/[a-z0-9-]+)*$/, 'Use lowercase letters, digits and hyphens, with / between segments')
export type Path = z.infer<typeof Path>

export const Prefix = z.union([z.literal('*'), Path])
export type Prefix = z.infer<typeof Prefix>
