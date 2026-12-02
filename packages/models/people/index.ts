import { z } from 'zod'

export const Account = z.enum(['none', 'team', 'api'])
export type Account = z.infer<typeof Account>

export const Status = z.enum(['active', 'idle', 'silent', 'pending', 'revoked', 'missing'])
export type Status = z.infer<typeof Status>

export const Cohort = z.enum(['heavy', 'low', 'idle'])
export type Cohort = z.infer<typeof Cohort>

export const Resolution = z.enum(['pending', 'done', 'rejected'])
export type Resolution = z.infer<typeof Resolution>
