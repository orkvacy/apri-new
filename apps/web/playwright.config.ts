import os from 'node:os';
import path from 'node:path';
import fs from 'node:fs';
import { defineConfig, devices } from '@playwright/test';

const testDSN = process.env.APRI_TEST_DSN;
if (!testDSN) {
  throw new Error('APRI_TEST_DSN is required (DSN of a *_test database), e.g. root:@tcp(127.0.0.1:3306)/new_apri_test');
}

const apiDir = path.resolve(__dirname, '../api');
const storageDir = fs.mkdtempSync(path.join(os.tmpdir(), 'apri-e2e-'));
const apiPort = 8081;
const webPort = 3100;
// PW_PROD=1: serve the web app with `next start` (requires a prior `npm run build`, built with
// NEXT_PUBLIC_SITE_URL=http://127.0.0.1:3100) instead of `next dev`.
const webCmd = process.env.PW_PROD ? 'next start' : 'next dev';
const apiURL = `http://127.0.0.1:${apiPort}`;
const webURL = `http://127.0.0.1:${webPort}`;

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  workers: 1,
  reporter: 'list',
  timeout: 60_000,
  use: { baseURL: webURL, trace: 'retain-on-failure' },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: [
    {
      // Reseed the *_test database, then run the Go API on :8081.
      command: 'go run ./cmd/seed-e2e && go run ./cmd/api',
      cwd: apiDir,
      url: `${apiURL}/api/public/settings`,
      reuseExistingServer: false,
      timeout: 180_000,
      env: {
        DATABASE_DSN: testDSN,
        HTTP_ADDR: `127.0.0.1:${apiPort}`,
        STORAGE_DIR: storageDir,
        APP_ENV: 'test',
        PUBLIC_BASE_URL: webURL,
        WEB_ORIGIN: webURL,
      },
    },
    {
      command: `npx ${webCmd} -H 127.0.0.1 -p ${webPort}`,
      cwd: __dirname,
      url: `${webURL}/id`,
      reuseExistingServer: false,
      timeout: 180_000,
      env: {
        API_INTERNAL_URL: apiURL,
        PUBLIC_BASE_URL: webURL,
        NEXT_PUBLIC_SITE_URL: webURL,
      },
    },
  ],
});
