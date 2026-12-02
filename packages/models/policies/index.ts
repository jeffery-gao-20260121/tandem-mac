import { z } from 'zod'

export const Policy = z.discriminatedUnion('key', [
  z.object({ key: z.literal('content_upload'), value: z.boolean() }),
  z.object({ key: z.literal('capture_images'), value: z.boolean() }),
  z.object({ key: z.literal('max_chars'), value: z.int().min(1_000, 'Must be at least 1,000').max(200_000, 'Must be at most 200,000') }),
  z.object({ key: z.literal('min_plugin_version'), value: z.string().regex(/^\d+\.\d+\.\d+$/, 'Use the x.y.z format') }),
  z.object({ key: z.literal('report_timezone'), value: z.string().min(1, 'Choose a time zone') }),
  z.object({ key: z.literal('heavy_user_ratio'), value: z.number().gt(0, 'Must be greater than 0').max(0.5, 'Must be at most 0.5') }),
  z.object({ key: z.literal('low_usage_turns'), value: z.int().min(1, 'Must be at least 1').max(100, 'Must be at most 100') }),
])
export type Policy = z.infer<typeof Policy>
