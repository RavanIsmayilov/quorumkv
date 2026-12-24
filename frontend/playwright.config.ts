import { defineConfig, devices } from '@playwright/test'

const baseURL = process.env.BASE_URL ?? 'http://127.0.0.1:8090'

export default defineConfig({
  testDir: './e2e',
  workers: 1,
  timeout: 45_000,
  expect: { timeout: 15_000 },
  use: { baseURL, trace: process.env.CI ? 'retain-on-failure' : 'off' },
  projects: [
    { name: 'desktop', use: devices['Desktop Chrome'] },
    { name: 'phone', use: devices['Pixel 7'] },
  ],
  webServer: {
    command: 'go build -o bin/ ./cmd/... && bin/quorumkv-console lab --dir "$(mktemp -d)"',
    cwd: '..',
    url: `${baseURL}/healthz`,
    stdout: 'pipe',
    timeout: 120_000,
    reuseExistingServer: !process.env.CI,
  },
})
