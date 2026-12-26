// Runs PostgreSQL inside Node with PGlite, so there is no server to install.
//   node db/db.mjs          keeps the data in memory, fresh on every start
//   node db/db.mjs ./data   keeps the data in a folder
import { existsSync, readFileSync } from 'node:fs'
import { PGlite } from '@electric-sql/pglite'
import { PGLiteSocketServer } from '@electric-sql/pglite-socket'

const db = await PGlite.create(process.argv[2])

// Load each file once, when its first table does not exist yet.
for (const [file, table] of [['seed.sql', 'accounts'], ['prices.sql', 'local_prices']]) {
  const { rows } = await db.query('SELECT to_regclass($1) AS found', [table])
  const path = new URL(file, import.meta.url) // next to this script
  if (rows[0].found || !existsSync(path)) continue
  await db.exec(readFileSync(path, 'utf8'))
  console.log('loaded', file)
}

const server = new PGLiteSocketServer({ db, host: '127.0.0.1', port: 5432, maxConnections: 5 })
await server.start()
console.log('PostgreSQL is ready on port 5432. Press Ctrl+C to stop.')
