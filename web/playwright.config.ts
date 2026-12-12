// End-to-end tests (make e2e): the real ./hearth binary with a fresh demo household, driven through
// the installed Google Chrome at desktop and phone sizes. Nothing touches ./data.
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { defineConfig, devices } from '@playwright/test'

const port = 8099
// The demo data folder, made fresh on every run.
const data = join(tmpdir(), 'hearth-e2e', 'data')

export default defineConfig({
  testDir: 'e2e',
  // One shared household: tests run one at a time so they don't trip over each other's changes.
  workers: 1,
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: [['list']],
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    channel: 'chrome',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    {
      name: 'desktop',
      testIgnore: /phone\.spec\.ts/,
      use: { viewport: { width: 1360, height: 900 } },
    },
    {
      name: 'phone',
      testMatch: /phone\.spec\.ts/,
      use: { ...devices['Pixel 7'], viewport: { width: 390, height: 844 } },
    },
  ],
  webServer: {
    command: `rm -rf ${data} && ../hearth seed-demo -data ${data} && ../hearth -addr 127.0.0.1:${port} -data ${data} -mqtt 127.0.0.1:18899`,
    url: `http://127.0.0.1:${port}/api/v1/status`,
    reuseExistingServer: false,
    timeout: 30_000,
    stdout: 'ignore',
    stderr: 'pipe',
  },
})
