import type { Operator } from './operator'

/** requiredOperator is the fixture every test uses. The values are made up
 *  and name nobody. Only the five required fields are set, so a test that
 *  wants an optional line sets it itself. */
export const requiredOperator: Operator = {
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

/** fullOperator sets every optional field as well. */
export const fullOperator: Operator = {
  ...requiredOperator,
  country: 'Exampleland',
  phone: '+00 123 4567890',
  representative: 'Example Representative',
  register: 'Example Register 1',
  vatId: 'XX123456789',
  contentResponsible: 'Example Editor',
  dataProtection: 'privacy@example.test',
}
