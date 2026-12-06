import { describe, expect, it } from 'vitest'

import {
  OPERATOR_PLACEHOLDER,
  loadOperator,
  parseOperator,
  readOperator,
  setOperatorForTest,
  useOperator,
  type Operator,
} from './operator'

const fixture: Operator = {
  name: 'Example Operator',
  street: 'Example Street 1',
  postalCode: '12345',
  city: 'Exampletown',
  email: 'contact@example.test',
  country: '',
  phone: '',
  representative: '',
  register: '',
  vatId: '',
  contentResponsible: '',
  dataProtection: '',
}

/** attr escapes a value the way govue's AttributeValue does, for a double
 *  quoted attribute. */
function attr(value: string): string {
  return value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&#34;')
    .replace(/'/g, '&#39;')
}

function docWith(content: string): Document {
  const doc = document.implementation.createHTMLDocument('x')
  doc.head.innerHTML = `<meta name="operator" content="${content}">`
  return doc
}

describe('parseOperator', () => {
  it('reads the JSON govue writes', () => {
    expect(parseOperator(JSON.stringify(fixture))).toEqual(fixture)
  })

  it('reads a missing optional field as an empty string', () => {
    const { name, street, postalCode, city, email } = fixture
    const parsed = parseOperator(JSON.stringify({ name, street, postalCode, city, email }))
    expect(parsed?.phone).toBe('')
    expect(parsed?.vatId).toBe('')
  })

  it('gives null for the unreplaced placeholder', () => {
    expect(parseOperator(OPERATOR_PLACEHOLDER)).toBeNull()
  })

  it('gives null for text that is not JSON', () => {
    expect(parseOperator('not json')).toBeNull()
  })

  it('gives null for an empty or missing content', () => {
    expect(parseOperator('')).toBeNull()
    expect(parseOperator(null)).toBeNull()
    expect(parseOperator(undefined)).toBeNull()
  })

  it.each(['name', 'street', 'postalCode', 'city', 'email'] as const)(
    'gives null when the required field %s is empty',
    (key) => {
      expect(parseOperator(JSON.stringify({ ...fixture, [key]: '' }))).toBeNull()
    },
  )

  it('gives null for JSON that is not an object', () => {
    expect(parseOperator('"text"')).toBeNull()
    expect(parseOperator('null')).toBeNull()
  })
})

describe('readOperator', () => {
  it('round trips a value with markup characters through the attribute escaping', () => {
    const hostile = { ...fixture, name: `A<b>"B" & 'C'</b>` }
    const doc = docWith(attr(JSON.stringify(hostile)))
    expect(readOperator(doc)).toEqual(hostile)
  })

  it('gives null for a page that still carries the placeholder', () => {
    expect(readOperator(docWith(OPERATOR_PLACEHOLDER))).toBeNull()
  })

  it('gives null for a page without the tag', () => {
    expect(readOperator(document.implementation.createHTMLDocument('x'))).toBeNull()
  })
})

describe('loadOperator', () => {
  it('stays null until the document is read, then holds the operator', () => {
    setOperatorForTest(null)
    expect(useOperator().value).toBeNull()
    loadOperator(docWith(attr(JSON.stringify(fixture))))
    expect(useOperator().value).toEqual(fixture)
    setOperatorForTest(null)
  })
})
