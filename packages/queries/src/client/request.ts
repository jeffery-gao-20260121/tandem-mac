import type { Endpoint, Input, Key, Output } from '@tandem/models'
import { api, Problem } from '@tandem/models'

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message)
  }
}

type Args<K extends Key> = Input<K> extends void ? [] : [input: Input<K>]

function locate(endpoint: Endpoint, input: Record<string, unknown>) {
  const rest = { ...input }
  const path = endpoint.path.replace(/:(\w+)/g, (_, name: string) => {
    const value = rest[name]
    delete rest[name]
    return encodeURIComponent(String(value))
  })
  if (endpoint.method !== 'GET') return path
  const query = new URLSearchParams(
    Object.entries(rest).flatMap(([key, value]) => (value === undefined ? [] : [[key, String(value)]])),
  ).toString()
  return query ? `${path}?${query}` : path
}

export async function request<K extends Key>(key: K, ...args: Args<K>): Promise<Output<K>> {
  const endpoint: Endpoint = api[key]
  const input = (endpoint.input.parse(args[0]) ?? {}) as Record<string, unknown>
  const read = endpoint.method === 'GET'
  const response = await fetch(locate(endpoint, input), {
    method: endpoint.method,
    credentials: 'same-origin',
    headers: read ? { Accept: 'application/json' } : { Accept: 'application/json', 'Content-Type': 'application/json' },
    body: read ? undefined : JSON.stringify(input),
  })
  const body: unknown = response.status === 204 ? undefined : await response.json().catch(() => undefined)
  if (!response.ok) {
    const problem = Problem.safeParse(body)
    throw problem.success
      ? new ApiError(response.status, problem.data.error.code, problem.data.error.message)
      : new ApiError(response.status, 'unknown', response.statusText || `HTTP ${response.status}`)
  }
  return endpoint.output.parse(body) as Output<K>
}
