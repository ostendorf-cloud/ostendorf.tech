// SPDX-License-Identifier: Apache-2.0

/** The prefix of the API on the host of the site. */
const SAME_HOST = '/api'

/**
 * The base URL of the API. static-server writes the setting into the page. Without one it is
 * empty, and outside static-server the placeholder is still there. Both mean the host of the site.
 */
export function apiBaseUrl(setting: string): string {
  if (!isHttpUrl(setting) || new URL(setting).hostname.endsWith('.invalid')) return SAME_HOST
  return setting.replace(/\/+$/, '')
}
