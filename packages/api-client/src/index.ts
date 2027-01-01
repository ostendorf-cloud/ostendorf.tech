// SPDX-License-Identifier: Apache-2.0

import createClient from 'openapi-fetch'
import type { components, paths } from './schema'

export type { components, paths }
export type Problem = components['schemas']['Problem']
export type InstagramPost = components['schemas']['InstagramPost']
export type Operator = components['schemas']['Operator']
export type Challenge = components['schemas']['Challenge']
export type Solution = components['schemas']['Solution']
export type ContactRequest = components['schemas']['ContactRequest']

/** An error answer of the API: the status, the stable code and the problem body. */
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly problem: Problem | undefined

  constructor(status: number, code: string, problem?: Problem) {
    super(`${status} ${code}`)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.problem = problem
  }

  /** The validation codes per field of a 400, or an empty object. */
  get fields(): Record<string, string> {
    return this.problem?.fields ?? {}
  }
}

/** Turns the error body of openapi-fetch and its response into an ApiError. */
export function toApiError(error: unknown, response: Response): ApiError {
  const problem = isProblem(error) ? error : undefined
  return new ApiError(response.status, problem?.code ?? 'unknown', problem)
}

function isProblem(value: unknown): value is Problem {
  return typeof value === 'object' && value !== null && 'code' in value
}

/** The client of the API. The base URL is the origin of the API, or /api on the host of the site. */
export function createApiClient(baseUrl = '/api', fetchImpl?: typeof fetch) {
  return createClient<paths>({ baseUrl, fetch: fetchImpl, credentials: 'omit' })
}

export type ApiClient = ReturnType<typeof createApiClient>

/** The address of the picture of a post. The base URL is the one of the client. */
export function instagramImagePath(id: string, baseUrl = '/api'): string {
  return `${baseUrl}/v1/instagram/${encodeURIComponent(id)}`
}
