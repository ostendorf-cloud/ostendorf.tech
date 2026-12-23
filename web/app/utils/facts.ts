// SPDX-License-Identifier: Apache-2.0

/** One entry of the counting facts: a label plus the whole number it counts up to. */
export interface Fact {
  label: string
  target: number
  suffix?: string
}
