// The start page has no content of its own. It sends the visitor to a language: the stored
// choice first, then the language of the browser, then German.
;(function () {
  var LOCALES = ['de', 'en']
  var stored = ''
  var match = document.cookie.match(/(?:^|; )site-locale=([^;]*)/)
  if (match) stored = decodeURIComponent(match[1])
  var chosen = LOCALES.indexOf(stored) >= 0 ? stored : ''
  if (!chosen) {
    var languages =
      navigator.languages && navigator.languages.length ? navigator.languages : [navigator.language]
    for (var i = 0; i < languages.length && !chosen; i++) {
      var code = String(languages[i] || '')
        .toLowerCase()
        .split('-')[0]
      if (LOCALES.indexOf(code) >= 0) chosen = code
    }
  }
  location.replace('/' + (chosen || 'de') + '/' + location.search + location.hash)
})()
