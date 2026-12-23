// SPDX-License-Identifier: Apache-2.0

/** A path with the trailing slash that static-server serves, keeping a query and a hash. */
export function withSlash(path: string): string {
  const match = /^([^?#]*)(.*)$/.exec(path)
  const clean = match?.[1] ?? path
  const rest = match?.[2] ?? ''
  return (clean.endsWith('/') ? clean : `${clean}/`) + rest
}
