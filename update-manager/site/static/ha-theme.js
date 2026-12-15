/*
 * Home Assistant theme sync.
 *
 * This runs as a blocking script in <head> (see gatsby-ssr.tsx) so the theme is
 * applied before first paint. It is plain, dependency-free ES5 for that reason.
 *
 * Under Ingress this page lives in an iframe that is same-origin with the Home
 * Assistant frontend, but the iframe does not inherit HA's CSS custom
 * properties. We copy the ones we use from the parent's computed style onto our
 * own <html>, and take light/dark from HA (not from prefers-color-scheme).
 * The parent is only ever read, never modified.
 *
 * Without a readable parent (direct port access, local dev, cross-origin) we
 * set nothing but the color scheme, taken from prefers-color-scheme; the CSS
 * variable fallbacks in ha-theme.css supply the colors.
 *
 * Note: this relies on HA frontend internals (the <home-assistant> element's
 * `hass.themes.darkMode`), not an official add-on API.
 */
(function () {
  "use strict"

  // HA variables our styles use. Add others only where our styles need them.
  var VARS = [
    "--primary-color",
    "--primary-background-color",
    "--card-background-color",
    "--data-table-background-color", // data table
    "--primary-text-color",
    "--secondary-text-color",
    "--divider-color",
    "--text-primary-color", // text/icons on the primary color
  ]

  var root = document.documentElement
  var prefersDark = window.matchMedia
    ? window.matchMedia("(prefers-color-scheme: dark)")
    : null
  var observing = null // parent <html> currently observed

  // The parent window, or null if there is no readable HA parent.
  function getParent() {
    try {
      var parent = window.parent
      if (!parent || parent === window) return null
      if (!parent.document || !parent.document.documentElement) return null
      return parent
    } catch (e) {
      return null // cross-origin: SecurityError
    }
  }

  // Parse "#rgb", "#rrggbb" or "rgb()/rgba()" into [r, g, b], else null.
  function parseColor(value) {
    var m = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(value)
    if (m) {
      var h = m[1]
      if (h.length === 3) h = h[0] + h[0] + h[1] + h[1] + h[2] + h[2]
      return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16)]
    }
    m = /^rgba?\(\s*(\d+)[,\s]+(\d+)[,\s]+(\d+)/i.exec(value)
    return m ? [+m[1], +m[2], +m[3]] : null
  }

  // Is the parent in dark mode? true / false, or null if it can't be told.
  function parentIsDark(parent, values) {
    try {
      var ha = parent.document.querySelector("home-assistant")
      var dark = ha && ha.hass && ha.hass.themes && ha.hass.themes.darkMode
      if (typeof dark === "boolean") return dark
    } catch (e) {
      // fall through to the heuristic
    }
    // hass isn't ready (or HA changed): guess from the page background
    var rgb = parseColor(values["--primary-background-color"] || "")
    if (rgb) return (rgb[0] * 299 + rgb[1] * 587 + rgb[2] * 114) / 1000 < 128
    return null
  }

  function sync() {
    var values = {}
    var dark = null
    var parent = getParent()

    if (parent) {
      try {
        var computed = parent.getComputedStyle(parent.document.documentElement)
        for (var i = 0; i < VARS.length; i++) {
          var v = computed.getPropertyValue(VARS[i]).trim()
          if (v) values[VARS[i]] = v
        }
        dark = parentIsDark(parent, values)
        observe(parent)
      } catch (e) {
        values = {}
        dark = null
      }
    }
    var themed = values["--primary-color"] !== undefined
    if (dark === null) dark = !!(prefersDark && prefersDark.matches)

    // Copy what exists in the parent; remove what no longer does.
    for (var j = 0; j < VARS.length; j++) {
      var name = VARS[j]
      if (values[name] !== undefined) {
        if (root.style.getPropertyValue(name) !== values[name]) root.style.setProperty(name, values[name])
      } else if (root.style.getPropertyValue(name)) {
        root.style.removeProperty(name)
      }
    }

    // Radix Themes picks light/dark from a class on <html>; `ha-themed` tells
    // ha-theme.css that HA's variables were copied (so it can derive accent tints).
    var scheme = dark ? "dark" : "light"
    root.classList.toggle("dark", dark)
    root.classList.toggle("light", !dark)
    root.classList.toggle("ha-themed", themed)
    if (root.style.colorScheme !== scheme) root.style.colorScheme = scheme
  }

  // Re-sync whenever the parent's <html> style/class changes (HA applies the
  // selected theme there). Read-only: observing does not modify the parent.
  function observe(parent) {
    var target = parent.document.documentElement
    if (observing === target || !parent.MutationObserver) return
    observing = target
    new parent.MutationObserver(sync).observe(target, {
      attributes: true,
      attributeFilter: ["style", "class"],
    })
  }

  sync()

  // Backstop for changes the observer can't see (e.g. darkMode flipping without
  // the parent's <html> changing). Cheap, read-only, and only with a parent.
  setInterval(function () {
    if (getParent()) sync()
  }, 1000)

  // Safety nets: a light/dark switch may not touch the parent's <html>, and
  // `hass` may not exist yet when we first run.
  if (prefersDark && prefersDark.addEventListener) prefersDark.addEventListener("change", sync)
  window.addEventListener("focus", sync)
  document.addEventListener("visibilitychange", sync)
  document.addEventListener("DOMContentLoaded", sync)
  window.addEventListener("load", sync)
})()
