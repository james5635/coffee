import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiTraceComponent } from './ai-trace.component';

describe('AiTraceComponent', () => {
  it('renders a plain status line when not collapsible', async () => {
    await render(AiTraceComponent, {
      inputs: { title: 'Ran pnpm test', status: 'error' },
    });
    expect(screen.getByText('Ran pnpm test')).toBeTruthy();
    expect(document.querySelector('.pi-times-circle')).toBeTruthy();
    expect(document.querySelector('[data-status="error"]')).toBeTruthy();
  });

  it('announces running status via a live region', async () => {
    await render(AiTraceComponent, {
      inputs: { title: 'Thinking', status: 'running', running: true },
    });
    expect(screen.getByText('Running')).toBeTruthy();
    expect(document.querySelector('[aria-live="polite"]')).toBeTruthy();
  });
});
