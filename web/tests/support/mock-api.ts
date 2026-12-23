// SPDX-License-Identifier: Apache-2.0

import type { FakeApi } from './fake-api'

/** Holds the fake client that the mocked `useApi` returns. A test replaces `current`. */
export const holder: { current: FakeApi } = { current: undefined as unknown as FakeApi }
