// SPDX-License-Identifier: Apache-2.0

import { vi } from 'vitest'
import type { InstagramPost, Operator, Problem } from '@ostendorf-tech/api-client'

/** The answers of a fake API client. A test sets what a call returns. */
export function createFakeApi() {
  const state = {
    posts: [] as InstagramPost[],
    operator: undefined as Operator | undefined,
    feedProblem: undefined as Problem | undefined,
    contactProblem: undefined as Problem | undefined,
  }

  const GET = vi.fn(async (path: string) => {
    if (path === '/v1/instagram') {
      if (state.feedProblem) {
        return {
          error: state.feedProblem,
          response: new Response(null, { status: state.feedProblem.status }),
        }
      }
      return { data: { posts: state.posts }, response: new Response(null, { status: 200 }) }
    }
    if (path === '/v1/operator') {
      if (!state.operator) {
        const problem: Problem = { code: 'not_found', status: 404, title: 'Not found' }
        return { error: problem, response: new Response(null, { status: 404 }) }
      }
      return { data: state.operator, response: new Response(null, { status: 200 }) }
    }
    if (path === '/v1/contact/challenge') {
      return {
        data: { algorithm: 'SHA-256', challenge: 'c', maxnumber: 1, salt: 's', signature: 'x' },
        response: new Response(null, { status: 200 }),
      }
    }
    throw new Error(`unexpected GET ${path}`)
  })

  const POST = vi.fn(async (path: string, _options?: unknown) => {
    if (path === '/v1/contact') {
      if (state.contactProblem) {
        return {
          error: state.contactProblem,
          response: new Response(null, { status: state.contactProblem.status }),
        }
      }
      return { data: undefined, response: new Response(null, { status: 204 }) }
    }
    throw new Error(`unexpected POST ${path}`)
  })

  return { state, GET, POST }
}

export type FakeApi = ReturnType<typeof createFakeApi>
