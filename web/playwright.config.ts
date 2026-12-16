import { defineConfig } from '@playwright/test';
export default defineConfig({
  testDir: './e2e', workers: 1, timeout: 15000,
  use: { browserName: 'chromium', headless: true, baseURL: 'http://127.0.0.1:5173' },
  webServer: { command: 'npm run dev -- --port 5173 --strictPort', url: 'http://127.0.0.1:5173', reuseExistingServer: false, timeout: 15000 },
});
