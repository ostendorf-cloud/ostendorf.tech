// The start page has no content of its own. It sends the visitor to a language: the stored
// choice first, then the language of the browser, then German.
;(function () {
  var LOCALES = ['de-DE', 'en-US']
  // The first slice stored the short codes. They still count, so a stored choice survives.
  var OLD = { de: 'de-DE', en: 'en-US' }
  // The primary subtag of a language picks the locale that starts with it (de-AT: de-DE).
  function pick(tag) {
    var primary = String(tag || '')
      .toLowerCase()
      .split('-')[0]
    for (var i = 0; i < LOCALES.length; i++) {
      if (LOCALES[i].toLowerCase().split('-')[0] === primary) return LOCALES[i]
    }
    return ''
  }
  var stored = ''
  var match = document.cookie.match(/(?:^|; )site-locale=([^;]*)/)
  if (match) stored = decodeURIComponent(match[1])
  var chosen = LOCALES.indexOf(stored) >= 0 ? stored : OLD[stored] || ''
  if (!chosen) {
    var languages =
      navigator.languages && navigator.languages.length ? navigator.languages : [navigator.language]
    for (var i = 0; i < languages.length && !chosen; i++) chosen = pick(languages[i])
  }
  location.replace('/' + (chosen || 'de-DE') + '/' + location.search + location.hash)
})()
