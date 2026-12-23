// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it, vi } from 'vitest'
import { findNumber, solveChallenge } from '~/utils/proof-of-work'

async function sha256(text: string): Promise<string> {
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text))
  return Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, '0')).join('')
}

async function challengeFor(number: number) {
  const salt = '00aa?expires=1&issued=0&'
  return {
    algorithm: 'SHA-256' as const,
    challenge: await sha256(salt + number),
    maxnumber: 300,
    salt,
    signature: 'sig',
  }
}

describe('proof of work', () => {
  it('finds the number that hashes to the challenge', async () => {
    expect(await findNumber(await challengeFor(42))).toBe(42)
  })

  it('fails when no number up to the maximum fits', async () => {
    const challenge = { ...(await challengeFor(42)), maxnumber: 10 }
    await expect(findNumber(challenge)).rejects.toThrow('no solution found')
  })

  it('returns the solution as the API takes it and waits until it is three seconds old', async () => {
    vi.useFakeTimers()
    try {
      const challenge = await challengeFor(7)
      const pending = solveChallenge(challenge)
      let done = false
      void pending.then(() => {
        done = true
      })
      await vi.advanceTimersByTimeAsync(2000)
      expect(done).toBe(false)
      await vi.advanceTimersByTimeAsync(1500)
      expect(await pending).toEqual({
        algorithm: 'SHA-256',
        challenge: challenge.challenge,
        number: 7,
        salt: challenge.salt,
        signature: 'sig',
      })
    } finally {
      vi.useRealTimers()
    }
  })
})
