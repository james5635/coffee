import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiStackTraceComponent } from './ai-stack-trace.component';

describe('AiStackTraceComponent', () => {
  it('shows the error title and separates app and framework frames', async () => {
    await render(AiStackTraceComponent, {
      inputs: {
        trace: 'TypeError: bad\n    at seed (app/seed.ts:27:34)\n    at load (node:internal/modules:10:1)',
      },
    });
    expect(screen.getByText('Failed: TypeError: bad')).toBeTruthy();
    expect(screen.getByText('seed in app/seed.ts:27')).toBeTruthy();
    expect(screen.getByText('1 framework frames')).toBeTruthy();
  });
});
