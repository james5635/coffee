import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiTestResultsComponent } from './ai-test-results.component';

describe('AiTestResultsComponent', () => {
  it('summarizes passing and failing suites', async () => {
    await render(AiTestResultsComponent, {
      inputs: {
        suites: [
          {
            name: 'cart.test.ts',
            tests: [{ name: 'adds item', status: 'passed' }],
          },
          {
            name: 'payment.test.ts',
            tests: [
              { name: 'retries card', status: 'failed', error: 'Expected 2 attempts' },
              { name: 'refunds', status: 'skipped' },
            ],
          },
        ],
      },
    });
    expect(screen.getByText('Ran 3 tests, 1 failed, 1 skipped')).toBeTruthy();
    expect(screen.getByText('Expected 2 attempts')).toBeTruthy();
  });

  it('shows running state before suites arrive', async () => {
    await render(AiTestResultsComponent, {
      inputs: { suites: [], streaming: true, command: 'pnpm test' },
    });
    expect(screen.getByText('Running pnpm test')).toBeTruthy();
  });
});
