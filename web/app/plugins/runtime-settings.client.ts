// SPDX-License-Identifier: Apache-2.0

// Reads /config.json once in the browser, after the app is mounted. The prerendered pages hold no
// setting, so the first client render must match them: a legal link appears when the file is
// loaded. A failed load hides the links and breaks nothing.
export default defineNuxtPlugin((nuxtApp) => {
  const settings = useRuntimeSettings()
  nuxtApp.hook('app:mounted', async () => {
    settings.value = await loadRuntimeSettings()
  })
})
