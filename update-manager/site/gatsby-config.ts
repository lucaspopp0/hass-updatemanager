import type { GatsbyConfig } from "gatsby"

const config: GatsbyConfig = {
  // Placeholder, replaced at serve time with the Home Assistant ingress path
  // (see server/api/site.go). Requires building with --prefix-paths.
  pathPrefix: "/__INGRESS_PREFIX__",
  proxy: [{ prefix: "/api", url: "http://localhost:8124" }],
  siteMetadata: {
    title: `Update Manager`,
    siteUrl: `https://www.yourdomain.tld`,
  },
  plugins: [],
}

export default config
