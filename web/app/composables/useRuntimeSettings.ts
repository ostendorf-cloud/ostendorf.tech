// SPDX-License-Identifier: Apache-2.0

import type { RuntimeSettings } from '~/utils/runtime-settings'

export function useRuntimeSettings() {
  return useState<RuntimeSettings>('runtime-settings', () => ({}))
}
