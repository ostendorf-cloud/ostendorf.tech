// SPDX-License-Identifier: Apache-2.0

import type { ApiClient } from '@ostendorf-tech/api-client'

export function useApi(): ApiClient {
  return useNuxtApp().$api as ApiClient
}
