// SPDX-License-Identifier: Apache-2.0

/** True for an absolute http or https address. */
export function isHttpUrl(value: string): boolean {
  try {
    const url = new URL(value)
    return url.protocol === 'https:' || url.protocol === 'http:'
  } catch {
    return false
  }
}
