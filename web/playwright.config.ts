import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig, devices } from '@playwright/test'

const currentDir = path.dirname(fileURLToPath(import.meta.url))
const serverDir = path.resolve(currentDir, '../server')
// 每次运行使用独立数据库，避免历史数据影响断言
const e2eDbPath = path.join(serverDir, 'data', `e2e-${Date.now()}.db`)

export default defineConfig({
  testDir: './e2e',
  globalTeardown: './e2e/global-teardown.ts',
  timeout: 90_000,
  expect: { timeout: 15_000 },
  fullyParallel: false,
  workers: 1,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
  use: {
    ...devices['Desktop Chrome'],
    channel: process.env.PW_CHANNEL || undefined,
    baseURL: 'http://127.0.0.1:3000',
    trace: 'retain-on-failure'
  },
  webServer: [
    {
      command: 'go run .',
      cwd: serverDir,
      url: 'http://127.0.0.1:18080/api/health',
      reuseExistingServer: !process.env.CI,
      timeout: 180_000,
      env: {
        APP_ENV: 'development',
        PORT: '18080',
        DB_PATH: e2eDbPath,
        CONTENT_DIR: path.join(serverDir, 'content'),
        JWT_SECRET: 'e2e-test-secret-key',
        ADMIN_USER: 'admin',
        ADMIN_PASS: 'admin123456',
        LOG_LEVEL: 'warn',
        GIN_MODE: 'release'
      }
    },
    {
      command: 'pnpm exec nuxt dev --port 3000 --host 127.0.0.1',
      cwd: currentDir,
      url: 'http://127.0.0.1:3000',
      reuseExistingServer: !process.env.CI,
      timeout: 240_000,
      env: {
        API_PROXY_TARGET: 'http://127.0.0.1:18080',
        NUXT_TELEMETRY_DISABLED: '1'
      }
    }
  ]
})
