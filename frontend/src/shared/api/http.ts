import { z } from '@/shared/lib/zod'
import { transport } from './transport'

export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: unknown
  signal?: AbortSignal
}

const problemSchema = z.object({ message: z.string() })

const unreachable = () =>
  new ApiError(0, 'The console program does not answer. Check that it is still running.')

async function send(path: string, { method = 'GET', body, signal }: RequestOptions) {
  try {
    return await transport().fetch(`/api${path}`, {
      method,
      signal,
      headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw unreachable()
  }
}

async function toApiError(response: Response) {
  const problem = problemSchema.safeParse(await response.json().catch(() => null))
  return new ApiError(
    response.status,
    problem.success ? problem.data.message : `The request failed (${response.status}).`,
  )
}

export async function request<T>(
  path: string,
  schema: z.ZodType<T>,
  options: RequestOptions = {},
): Promise<T> {
  const response = await send(path, options)
  if (!response.ok) throw await toApiError(response)
  return schema.parse(await response.json())
}
