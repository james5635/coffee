import { defineConfig } from 'vitest/config';

// Base Vitest config picked up by the @angular/build:unit-test builder
// (runnerConfig: true in angular.json). Component specs render PrimeNG
// components through Testing Library; on a loaded machine a single render
// can exceed Vitest's 5000ms default, so give tests headroom and cap
// worker fan-out (all workers share the same jsdom/CPU budget).
export default defineConfig({
  test: {
    testTimeout: 20000,
    hookTimeout: 20000,
    maxWorkers: 2,
  },
});
