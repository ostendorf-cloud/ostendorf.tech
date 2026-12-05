import { render, screen } from '@testing-library/vue'
import { afterEach, describe, expect, it } from 'vitest'

import { telHref, whatsappHref } from '../data/channels'
import { createAppI18n } from '../i18n'
import { setOperatorForTest } from '../lib/operator'
import { fullOperator, requiredOperator } from '../lib/operatorFixture'
import ContactChannels from './ContactChannels.vue'

function renderChannels() {
  return render(ContactChannels, { global: { plugins: [createAppI18n('de')] } })
}

afterEach(() => setOperatorForTest(null))

describe('ContactChannels', () => {
  it('links every channel to its destination', () => {
    setOperatorForTest(fullOperator)
    renderChannels()

    expect(screen.getByRole('link', { name: /E-Mail/ })).toHaveAttribute(
      'href',
      'mailto:contact@example.test',
    )
    expect(screen.getByRole('link', { name: /Telefon/ })).toHaveAttribute(
      'href',
      'tel:+001234567890',
    )
    expect(screen.getByRole('link', { name: /WhatsApp/ })).toHaveAttribute(
      'href',
      'https://wa.me/001234567890',
    )
    expect(screen.getByRole('link', { name: /Instagram/ })).toHaveAttribute(
      'href',
      'https://instagram.com/simonostendorf.vtech',
    )
    expect(screen.getByRole('link', { name: /Facebook/ })).toHaveAttribute(
      'href',
      'https://facebook.com/simonostendorf.vtech/',
    )
  })

  it('shows the operator values as the channel values', () => {
    setOperatorForTest(fullOperator)
    renderChannels()

    expect(screen.getByRole('link', { name: /E-Mail/ })).toHaveTextContent('contact@example.test')
    expect(screen.getByRole('link', { name: /Telefon/ })).toHaveTextContent('+00 123 4567890')
  })

  it('leaves the phone and WhatsApp channels out without a phone number', () => {
    setOperatorForTest(requiredOperator)
    renderChannels()

    expect(screen.getByRole('link', { name: /E-Mail/ })).toBeVisible()
    expect(screen.queryByRole('link', { name: /Telefon/ })).toBeNull()
    expect(screen.queryByRole('link', { name: /WhatsApp/ })).toBeNull()
  })

  it('shows only the social profiles before the operator is loaded', () => {
    setOperatorForTest(null)
    renderChannels()

    expect(screen.queryByRole('link', { name: /E-Mail/ })).toBeNull()
    expect(screen.getAllByRole('link')).toHaveLength(2)
  })

  it('opens only the third party channels in a new tab', () => {
    setOperatorForTest(fullOperator)
    renderChannels()

    expect(screen.getByRole('link', { name: /E-Mail/ })).not.toHaveAttribute('target')
    expect(screen.getByRole('link', { name: /Telefon/ })).not.toHaveAttribute('target')
    expect(screen.getByRole('link', { name: /WhatsApp/ })).toHaveAttribute('target', '_blank')
    expect(screen.getByRole('link', { name: /Instagram/ })).toHaveAttribute('target', '_blank')
    expect(screen.getByRole('link', { name: /Facebook/ })).toHaveAttribute('target', '_blank')
  })

  it('names the list for a screen reader', () => {
    renderChannels()

    expect(screen.getByRole('list', { name: 'Kontaktwege' })).toBeVisible()
  })
})

describe('phone links', () => {
  it('keeps the digits and a leading plus only', () => {
    expect(telHref('+00 (123) 456-7890')).toBe('tel:+001234567890')
    expect(telHref('0 123 45+6')).toBe('tel:0123456')
  })

  it('returns nothing for a number without a digit', () => {
    expect(telHref('')).toBe('')
    expect(telHref('n/a')).toBe('')
    expect(whatsappHref('+')).toBe('')
  })

  it('builds the wa.me link from the digits', () => {
    expect(whatsappHref('+00 123 4567890')).toBe('https://wa.me/001234567890')
  })
})
