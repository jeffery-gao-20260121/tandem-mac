import { Failure } from '@tandem/models/api'

const codes = ['invalid_request', 'unauthenticated', 'forbidden', 'impersonation', 'not_found', 'conflict', 'member_inactive', 'payload_too_large', 'rate_limited', 'unavailable', 'internal', 'network'] as const
type Code = (typeof codes)[number]

const read = (error: unknown) => (error instanceof Error ? (error as Error & { status?: unknown; info?: unknown }) : undefined)

export function status(error: unknown) {
  const value = read(error)?.status
  return typeof value === 'number' ? value : undefined
}

export function code(error: unknown): Code {
  const parsed = Failure.safeParse(read(error)?.info)
  return codes.find((item) => parsed.success && item === parsed.data.error.code) ?? (status(error) === undefined ? 'network' : 'internal')
}
