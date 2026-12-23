// SPDX-License-Identifier: Apache-2.0

// Writes src/schema.d.ts from api/openapi.yaml. With --check it writes nothing and exits with
// a non-zero code when the file is stale.
import { readFileSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import openapiTS, { astToString } from 'openapi-typescript'

const spec = new URL('../../../api/openapi.yaml', import.meta.url)
const target = fileURLToPath(new URL('../src/schema.d.ts', import.meta.url))
const header = '// Generated from api/openapi.yaml by scripts/generate.ts. Do not edit.\n\n'

const ast = await openapiTS(spec)
const next = header + astToString(ast)

if (process.argv.includes('--check')) {
  let current = ''
  try {
    current = readFileSync(target, 'utf8')
  } catch {
    // A missing file is stale.
  }
  if (current !== next) {
    console.error('src/schema.d.ts is stale. Run: task generate:api-client')
    process.exit(1)
  }
} else {
  writeFileSync(target, next)
}
