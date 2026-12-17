#!/usr/bin/env node
// Minimal fake Home Assistant Supervisor, enough for the Update Manager server
// to list updateable entities. No dependencies. Usage: node mock-ha.js [port]
// (default 8123). Point the server at it with SUPERVISOR_HOST=127.0.0.1:<port>.
const http = require("http")

const update = (id, name, installed, latest, extra = {}) => ({
  entity_id: `update.${id}`,
  state: installed === latest ? "off" : "on",
  attributes: {
    friendly_name: name,
    auto_update: false,
    installed_version: installed,
    latest_version: latest,
    in_progress: false,
    ...extra,
  },
})

// Edit freely to cover the states your PR changes (long names, many rows, none pending).
const states = [
  update("home_assistant_core_update", "Home Assistant Core", "2025.1.0", "2025.2.1", {
    in_progress: true,
    update_percentage: 42,
  }),
  update("home_assistant_operating_system_update", "Home Assistant Operating System", "14.0", "14.1"),
  update("home_assistant_supervisor_update", "Home Assistant Supervisor", "2025.01.0", "2025.01.0"),
  // Installing, but the integration reports no percentage
  update("studio_code_server_update", "Studio Code Server", "5.17.3", "5.18.0", {
    in_progress: true,
    update_percentage: null,
  }),
  update("mosquitto_broker_update", "Mosquitto broker", "6.4.1", "6.4.1"),
  update("zigbee2mqtt_update", "Zigbee2MQTT", "1.42.0", "2.0.0"),
]

const json = (res, code, body) => {
  res.writeHead(code, { "Content-Type": "application/json" })
  res.end(JSON.stringify(body))
}

http
  .createServer((req, res) => {
    const url = req.url.split("?")[0]
    if (req.method === "GET" && url === "/core/api/states") return json(res, 200, states)
    const m = url.match(/^\/core\/api\/states\/(.+)$/)
    if (req.method === "GET" && m) {
      const s = states.find((x) => x.entity_id === m[1])
      return s ? json(res, 200, s) : json(res, 404, { message: "not found" })
    }
    if (req.method === "GET" && url === "/addons") return json(res, 200, { addons: [] })
    if (req.method === "POST") return json(res, 200, []) // services, restart, ...
    json(res, 404, { message: "not found" })
  })
  .listen(Number(process.argv[2] || 8123), "127.0.0.1")
