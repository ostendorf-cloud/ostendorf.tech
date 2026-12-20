// Reads /config.json once in the browser. The prerendered pages hold no setting, so a legal
// link appears when the file is loaded. A failed load hides the links and breaks nothing.
export default defineNuxtPlugin(async () => {
  const settings = useRuntimeSettings()
  settings.value = await loadRuntimeSettings()
})
