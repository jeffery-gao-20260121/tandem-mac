import { z } from 'zod'

export const Path = z.string().regex(/^[a-z0-9-]+(?:\/[a-z0-9-]+)*$/, '每段只能有小写字母、数字和连字符，用 / 分隔')
export type Path = z.infer<typeof Path>

export const Prefix = z.union([z.literal('*'), Path])
export type Prefix = z.infer<typeof Prefix>
