// SPDX-License-Identifier: Apache-2.0

import { defineVitestConfig } from '@nuxt/test-utils/config'

export default defineVitestConfig({
  test: {
    environment: 'nuxt',
    include: ['tests/**/*.test.ts'],
    environmentOptions: { nuxt: { domEnvironment: 'happy-dom' } },
  },
})
