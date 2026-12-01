import { z } from 'zod'

export const Option = z.object({
  value: z.string(),
  label: z.string(),
})
export type Option<T extends string = string> = { value: T; label: string }

export const Axis = z.object({
  key: z.string(),
  label: z.string(),
})
export type Axis = z.infer<typeof Axis>
