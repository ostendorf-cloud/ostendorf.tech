// SPDX-License-Identifier: Apache-2.0

/** The settings that static-server writes to /config.json at start. */
export interface RuntimeSettings {
  imprint_url?: string
  privacy_url?: string
}

export class RuntimeSettingsError extends Error {
  constructor(message: string) {
    super(message)
    this.name = 'RuntimeSettingsError'
  }
}

const KEYS = ['imprint_url', 'privacy_url'] as const

export function isHttpUrl(value: string): boolean {
  try {
    const url = new URL(value)
    return url.protocol === 'https:' || url.protocol === 'http:'
  } catch {
    return false
  }
}

/** Parses the body of /config.json. An unknown key is ignored, a bad value throws. */
export function parseRuntimeSettings(input: unknown): RuntimeSettings {
  if (typeof input !== 'object' || input === null || Array.isArray(input)) {
    throw new RuntimeSettingsError('config.json is not an object')
  }
  const record = input as Record<string, unknown>
  const settings: RuntimeSettings = {}
  for (const key of KEYS) {
    const value = record[key]
    if (value === undefined || value === '') continue
    if (typeof value !== 'string' || !isHttpUrl(value)) {
      throw new RuntimeSettingsError(`${key} is not an http or https address`)
    }
    settings[key] = value
  }
  return settings
}

/** Loads /config.json. A failure gives no settings: the legal links stay hidden. */
export async function loadRuntimeSettings(
  fetchImpl: typeof fetch = fetch,
  path = '/config.json',
): Promise<RuntimeSettings> {
  try {
    const response = await fetchImpl(path, { credentials: 'omit', cache: 'no-cache' })
    if (!response.ok) return {}
    return parseRuntimeSettings(await response.json())
  } catch {
    return {}
  }
}
