// SPDX-License-Identifier: Apache-2.0

import type { Challenge, Solution } from '@ostendorf-tech/api-client'

const MIN_AGE_MS = 3000

function hex(buffer: ArrayBuffer): string {
  return Array.from(new Uint8Array(buffer), (b) => b.toString(16).padStart(2, '0')).join('')
}

/** The number whose hash with the salt equals the challenge, as the server checks it. */
export async function findNumber(challenge: Challenge, signal?: AbortSignal): Promise<number> {
  const encoder = new TextEncoder()
  for (let n = 0; n <= challenge.maxnumber; n++) {
    if (signal?.aborted) throw new DOMException('aborted', 'AbortError')
    const digest = await crypto.subtle.digest('SHA-256', encoder.encode(challenge.salt + n))
    if (hex(digest) === challenge.challenge) return n
    // Give the page room to paint now and then.
    if (n % 2000 === 1999) await new Promise((resolve) => setTimeout(resolve))
  }
  throw new Error('no solution found')
}

/** Solves the challenge. The server accepts a solution only after it is three seconds old. */
export async function solveChallenge(challenge: Challenge, now = Date.now): Promise<Solution> {
  const started = now()
  const number = await findNumber(challenge)
  const wait = MIN_AGE_MS - (now() - started)
  if (wait > 0) await new Promise((resolve) => setTimeout(resolve, wait))
  return {
    algorithm: challenge.algorithm,
    challenge: challenge.challenge,
    number,
    salt: challenge.salt,
    signature: challenge.signature,
  }
}
