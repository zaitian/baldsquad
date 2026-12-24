import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

export default async function globalTeardown() {
  const dataDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../server/data')
  if (!fs.existsSync(dataDir)) return
  for (const name of fs.readdirSync(dataDir)) {
    if (name.startsWith('e2e-') && (name.endsWith('.db') || name.endsWith('.db-wal') || name.endsWith('.db-shm'))) {
      try {
        fs.rmSync(path.join(dataDir, name), { force: true })
      } catch {
        // 文件仍被占用时忽略，下次运行会生成新的独立数据库
      }
    }
  }
}
