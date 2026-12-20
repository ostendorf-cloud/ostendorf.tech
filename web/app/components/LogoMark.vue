<script setup lang="ts">
/** The fader mark alone: five mixer faders, four knobs cut out of the tracks. The gradient stops
 * are the logo tokens of app.css. */
withDefaults(
  defineProps<{
    /** Edge length in pixels. The header and the footer take the default;
     *  the hero asks for a much larger one. */
    size?: number
    /** Lets the four knobs slide in their tracks, each at its own tempo and
     *  without end, the way the old site's own hero and Über mich logos
     *  did. Off by default, so the header and the footer stay calm. The
     *  slide starts once the script has run, because only then can the
     *  visitor stop it; the prerendered mark is at rest. */
    animated?: boolean
    /** Freezes the knobs where they are: the visitor's own pause button
     *  (WCAG 2.2.2), the same state that freezes the hero's beams. */
    paused?: boolean
  }>(),
  { size: 32, animated: false, paused: false },
)

// Set in onMounted, so the server render and the first client render agree
// and the knobs never move where no pause button exists.
const live = ref(false)
onMounted(() => {
  live.value = true
})

const gradientId = `logo-mark-gradient-${useId()}`
const maskId = `logo-mark-cut-${useId()}`
</script>

<template>
  <svg
    viewBox="0 0 79.8 80.6"
    :width="size"
    :height="size"
    :class="{ 'logo-mark-animated': animated && live, 'is-paused': paused }"
    aria-hidden="true"
    focusable="false"
  >
    <defs>
      <linearGradient
        :id="gradientId"
        x1="0"
        y1="0"
        x2="0"
        y2="80.6"
        gradientUnits="userSpaceOnUse"
      >
        <stop offset="0" class="logo-mark-stop-start" />
        <stop offset="1" class="logo-mark-stop-end" />
      </linearGradient>
      <mask :id="maskId" maskUnits="userSpaceOnUse" x="-10" y="-10" width="100" height="101">
        <rect x="-10" y="-10" width="100" height="101" fill="#fff" />
        <circle class="logo-knob knob-1" cx="13.7" cy="45" r="6.45" fill="#000" />
        <circle class="logo-knob knob-2" cx="31.15" cy="62.2" r="6.45" fill="#000" />
        <circle class="logo-knob knob-3" cx="48.6" cy="30.6" r="6.45" fill="#000" />
        <circle class="logo-knob knob-4" cx="66.05" cy="45" r="6.45" fill="#000" />
      </mask>
    </defs>
    <g :fill="`url(#${gradientId})`">
      <g :mask="`url(#${maskId})`">
        <rect x="0" y="0" width="10" height="61.2" rx="5" />
        <rect x="17.45" y="19.4" width="10" height="61.2" rx="5" />
        <rect x="34.9" y="0" width="10" height="80.6" rx="5" />
        <rect x="52.35" y="0" width="10" height="61.2" rx="5" />
        <rect x="69.8" y="19.4" width="10" height="61.2" rx="5" />
      </g>
      <circle class="logo-knob knob-1" cx="13.7" cy="45" r="2.3" />
      <circle class="logo-knob knob-2" cx="31.15" cy="62.2" r="2.3" />
      <circle class="logo-knob knob-3" cx="48.6" cy="30.6" r="2.3" />
      <circle class="logo-knob knob-4" cx="66.05" cy="45" r="2.3" />
    </g>
  </svg>
</template>
