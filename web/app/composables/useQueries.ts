// SPDX-License-Identifier: Apache-2.0

import { ApiError, toApiError } from '@ostendorf-tech/api-client'
import type { ContactRequest, InstagramPost, Operator } from '@ostendorf-tech/api-client'
import { solveChallenge } from '~/utils/proof-of-work'

export const queryKeys = {
  instagram: ['instagram'] as const,
  operator: ['operator'] as const,
}

/** The posts of the feed. The query runs in the browser only, so the HTML holds no API data. */
export function useInstagramFeed() {
  const api = useApi()
  return useQuery({
    key: queryKeys.instagram,
    enabled: () => import.meta.client,
    staleTime: 5 * 60_000,
    query: async (): Promise<InstagramPost[]> => {
      const { data, error, response } = await api.GET('/v1/instagram')
      if (error !== undefined || !data) throw toApiError(error, response)
      return data.posts.filter((post) => isHttpUrl(post.permalink))
    },
  })
}

/** The operator of the site. Without it the page keeps its neutral texts. */
export function useOperator() {
  const api = useApi()
  return useQuery({
    key: queryKeys.operator,
    enabled: () => import.meta.client,
    staleTime: 60 * 60_000,
    query: async (): Promise<Operator> => {
      const { data, error, response } = await api.GET('/v1/operator')
      if (error !== undefined || !data) throw toApiError(error, response)
      return data
    },
  })
}

export type ContactInput = Pick<ContactRequest, 'name' | 'email' | 'message'> & {
  /** The honeypot. Humans leave it empty. */
  website?: string
}

/** Sends the contact form: fetch a challenge, solve it, then post the message. */
export function useSendContact() {
  const api = useApi()
  return useMutation({
    mutation: async (input: ContactInput): Promise<void> => {
      const challenge = await api.GET('/v1/contact/challenge')
      if (challenge.error !== undefined || !challenge.data) {
        throw toApiError(challenge.error, challenge.response)
      }
      const pow = await solveChallenge(challenge.data)
      const { error, response } = await api.POST('/v1/contact', { body: { ...input, pow } })
      if (error !== undefined) throw toApiError(error, response)
      if (!response.ok) throw new ApiError(response.status, 'unknown')
    },
  })
}
