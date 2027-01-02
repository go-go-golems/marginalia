// The tests in a browser. They need a built program: make test-browser
import { defineConfig } from 'vitest/config';

export default defineConfig({
  test: {
    include: ['e2e/**/*.test.ts'],
    testTimeout: 60_000,
    expect: { poll: { timeout: 8000 } }, // as long as the other waits
  },
});
