// SPDX-License-Identifier: Apache-2.0

import { createApiClient } from '@ostendorf-tech/api-client'

export default defineNuxtPlugin(() => {
  return { provide: { api: createApiClient(apiBaseUrl(useRuntimeConfig().public.apiUrl)) } }
})
