import { defineConfig, devices } from '@playwright/test'

export default defineConfig({
  testDir: 'tests/e2e',
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
  use: { baseURL: 'http://localhost:5173', trace: 'on-first-retry' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: [
    { command: 'npm run mock:api', port: 4010, reuseExistingServer: !process.env.CI },
    { command: 'npm run dev -- --port 5173 --strictPort', port: 5173, reuseExistingServer: !process.env.CI },
  ],
})
