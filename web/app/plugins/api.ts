// SPDX-License-Identifier: Apache-2.0

import { createApiClient } from '@ostendorf-tech/api-client'

// The browser calls the same origin under /api. The site proxy maps the prefix to the API.
export default defineNuxtPlugin(() => {
  return { provide: { api: createApiClient('/api') } }
})
