// The pages of the old addresses name their target in the meta refresh. This script follows it
// with the search and the hash of the request. It is a file because the CSP allows no inline script.
;(function () {
  var meta = document.querySelector('meta[http-equiv="refresh"]')
  var content = (meta && meta.getAttribute('content')) || ''
  var match = content.match(/url=(\/[^\s]*)/i)
  if (!match || match[1].indexOf('//') === 0) return
  location.replace(match[1] + location.search + location.hash)
})()
