import * as React from "react"
import type { GatsbySSR } from "gatsby"
import { withPrefix } from "gatsby"
import Root from "./src/components/root"

export const wrapRootElement: GatsbySSR["wrapRootElement"] = ({ element }) => (
  <Root>{element}</Root>
)

// Blocking script so the Home Assistant theme and the light/dark class Radix Themes
// reads from <html> are set before first paint. It falls back to the OS-level
// prefers-color-scheme when the site isn't running inside Home Assistant.
export const onRenderBody: GatsbySSR["onRenderBody"] = ({ setHeadComponents }) => {
  setHeadComponents([<script key="ha-theme" src={withPrefix("/ha-theme.js")} />])
}
