import { shallowRef, type ShallowRef } from 'vue'

/** OPERATOR_PLACEHOLDER is the content every prerendered page carries in its
 *  operator meta tag. The frontend server replaces it at startup with the
 *  operator of the deployment, through govue's operator.Inject. The same
 *  string is operatorPlaceholder in cmd/frontend/operator.go. */
export const OPERATOR_PLACEHOLDER = '__OSTENDORF_TECH_OPERATOR__'

/** OPERATOR_META_NAME is the name of the meta tag that holds the operator. */
export const OPERATOR_META_NAME = 'operator'

/** Operator is the person or company the legal pages name. It mirrors the
 *  JSON govue's operator package writes. The five required fields are
 *  always set, an optional one is an empty string when the deployment
 *  leaves it out, and its line is then left out of the page. */
export interface Operator {
  name: string
  street: string
  postalCode: string
  city: string
  email: string
  country: string
  phone: string
  representative: string
  register: string
  vatId: string
  contentResponsible: string
  dataProtection: string
}

const REQUIRED = ['name', 'street', 'postalCode', 'city', 'email'] as const
const OPTIONAL = [
  'country',
  'phone',
  'representative',
  'register',
  'vatId',
  'contentResponsible',
  'dataProtection',
] as const

/** parseOperator reads the content of the meta tag. It returns null for the
 *  unreplaced placeholder, for text that is not JSON and for JSON without
 *  every required field, so no page shows a half empty operator. An
 *  optional field that is missing reads as an empty string. */
export function parseOperator(content: string | null | undefined): Operator | null {
  if (!content || content.includes(OPERATOR_PLACEHOLDER)) return null
  let raw: unknown
  try {
    raw = JSON.parse(content)
  } catch {
    return null
  }
  if (typeof raw !== 'object' || raw === null) return null
  const record = raw as Record<string, unknown>
  const out: Record<string, string> = {}
  for (const key of REQUIRED) {
    const value = record[key]
    if (typeof value !== 'string' || value.trim() === '') return null
    out[key] = value
  }
  for (const key of OPTIONAL) {
    const value = record[key]
    out[key] = typeof value === 'string' ? value : ''
  }
  return out as unknown as Operator
}

/** readOperator reads the operator out of a document's meta tag. */
export function readOperator(doc: Document): Operator | null {
  const meta = doc.querySelector(`meta[name="${OPERATOR_META_NAME}"]`)
  return parseOperator(meta?.getAttribute('content'))
}

const operator: ShallowRef<Operator | null> = shallowRef(null)

/** useOperator is the one place views and components read the operator
 *  from. It is null until loadOperator ran, and on a server render, so the
 *  prerendered markup holds no operator fact and hydration matches. */
export function useOperator(): Readonly<ShallowRef<Operator | null>> {
  return operator
}

/** loadOperator reads the document once. main.ts calls it after the app
 *  mounted, so the hydrated markup and the prerendered markup agree. */
export function loadOperator(doc: Document = document): void {
  operator.value = readOperator(doc)
}

/** setOperatorForTest replaces the shared operator. Tests only. */
export function setOperatorForTest(value: Operator | null): void {
  operator.value = value
}
