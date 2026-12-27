const fs = require('node:fs')
const path = require('node:path')

// Projecthooks krijgen geen PLUGIN_DATA. Hiermee herkent Ponytail Codex.
process.env.PLUGIN_DATA = path.join(__dirname, '.ponytail')
const hook = process.argv[2]
if (!['activate', 'subagent', 'mode-tracker'].includes(hook)) {
  throw new Error('Onbekende Ponytail-hook')
}
const file = path.join(__dirname, '../tools/node_modules/@dietrichgebert/ponytail/hooks', `ponytail-${hook}.js`)
if (fs.existsSync(file)) require(file)
