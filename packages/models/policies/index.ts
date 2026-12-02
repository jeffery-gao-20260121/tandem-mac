import { z } from 'zod'

export const Policy = z.discriminatedUnion('key', [
  z.object({ key: z.literal('content_upload'), value: z.boolean() }),
  z.object({ key: z.literal('capture_images'), value: z.boolean() }),
  z.object({ key: z.literal('max_chars'), value: z.int().min(1_000, '不能小于 1,000').max(200_000, '不能超过 200,000') }),
  z.object({ key: z.literal('min_plugin_version'), value: z.string().regex(/^\d+\.\d+\.\d+$/, '格式应为 x.y.z') }),
  z.object({ key: z.literal('report_timezone'), value: z.string().min(1, '请选择时区') }),
  z.object({ key: z.literal('heavy_user_ratio'), value: z.number().gt(0, '要大于 0').max(0.5, '不能超过 0.5') }),
  z.object({ key: z.literal('low_usage_turns'), value: z.int().min(1, '至少为 1').max(100, '不能超过 100') }),
])
export type Policy = z.infer<typeof Policy>
