// SPDX-License-Identifier: Apache-2.0

import type { Operator } from '@ostendorf-tech/api-client'
import { FACEBOOK_PROFILE_URL, INSTAGRAM_PROFILE_URL } from './profiles'

/**
 * The contact channels shown on the home page's Kontakt section and in the
 * footer's social row. The i18n catalogs hold the label under
 * home.contact.channels.<key>.label; this file holds everything that does
 * not translate: the icon and the href. The email, phone and WhatsApp
 * channels come from the operator of the deployment, so they exist only
 * once the operator is loaded and, for the two phone channels, only when the
 * operator has a phone number.
 */
export type ChannelKey = 'email' | 'phone' | 'whatsapp' | 'instagram' | 'facebook'

export interface Channel {
  key: ChannelKey
  href: string
  /** Opens in a new tab: true for a third party site, false for mailto/tel. */
  external: boolean
  /** The value shown for an operator channel. Empty for a fixed channel,
   *  whose value the i18n catalog holds. */
  value: string
}

/** The channels that name the site's own social profiles. They are part of
 *  the site, not of the operator facts. */
const instagram: Channel = {
  key: 'instagram',
  href: INSTAGRAM_PROFILE_URL,
  external: true,
  value: '',
}

const facebook: Channel = {
  key: 'facebook',
  href: FACEBOOK_PROFILE_URL,
  external: true,
  value: '',
}

/** telHref returns the tel: link of a phone number, or an empty string when
 *  the number holds no digit. Only digits and a leading plus stay. */
export function telHref(phone: string): string {
  const number = phone.replace(/[^\d+]/g, '').replace(/(?!^)\+/g, '')
  return /\d/.test(number) ? `tel:${number}` : ''
}

/** whatsappHref returns the wa.me link of a phone number in international
 *  format, or an empty string when the number holds no digit. */
export function whatsappHref(phone: string): string {
  const digits = phone.replace(/\D/g, '')
  return digits === '' ? '' : `https://wa.me/${digits}`
}

/** channelsFor lists the channels in display order for an operator: phone,
 *  WhatsApp, Instagram, e-mail, Facebook, the order of the profile on
 *  me.ostendorf.link. Without an operator it lists the social profiles only. */
export function channelsFor(operator: Operator | null): Channel[] {
  const list: Channel[] = []
  if (operator) {
    const phone = operator.phone ?? ''
    const tel = telHref(phone)
    if (tel) {
      list.push({ key: 'phone', href: tel, external: false, value: phone })
    }
    const wa = whatsappHref(phone)
    if (wa) {
      list.push({ key: 'whatsapp', href: wa, external: true, value: phone })
    }
  }
  list.push(instagram)
  if (operator) {
    list.push({
      key: 'email',
      href: `mailto:${operator.email}`,
      external: false,
      value: operator.email,
    })
  }
  list.push(facebook)
  return list
}
