// The old /imprint and /privacy address a setting of the operator. The page names it in
// data-setting on <html>. The script reads /config.json and goes to the address, if it is http or https.
;(function () {
  var setting = document.documentElement.getAttribute('data-setting')
  if (!setting) return
  fetch('/config.json', { credentials: 'omit', cache: 'no-cache' })
    .then(function (response) {
      if (!response.ok) throw new Error('config')
      return response.json()
    })
    .then(function (config) {
      var value = config && config[setting]
      if (typeof value !== 'string') return
      var url = new URL(value, location.href)
      if (url.protocol !== 'http:' && url.protocol !== 'https:') return
      location.replace(url.href)
    })
    .catch(function () {})
})()
