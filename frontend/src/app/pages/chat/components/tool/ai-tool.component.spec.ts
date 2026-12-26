import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiToolComponent } from './ai-tool.component';
import type { AiToolPart } from '../shared/ai-types';

const base: AiToolPart = {
  id: 't1',
  name: 'runCommand',
  label: 'runCommand',
  state: 'input-available',
  input: { command: 'pnpm test' },
};

describe('AiToolComponent', () => {
  it('shows Running while streaming and Failed when the stream stops', async () => {
    const { fixture } = await render(AiToolComponent, {
      inputs: { part: base, streaming: true },
    });
    expect(screen.getByText('Running pnpm test')).toBeTruthy();

    await fixture.componentRef.setInput('streaming', false);
    fixture.changeDetectorRef.detectChanges();
    expect(screen.getByText('Failed to run pnpm test')).toBeTruthy();
  });

  it('renders successful output and error text', async () => {
    const { fixture } = await render(AiToolComponent, {
      inputs: { part: { ...base, state: 'output-available', output: { stdout: '15 passed' } } },
    });
    expect(screen.getByText('Ran pnpm test')).toBeTruthy();
    expect(screen.getByText('15 passed')).toBeTruthy();

    await fixture.componentRef.setInput('part', {
      ...base,
      state: 'output-error',
      errorText: 'command not found',
    });
    fixture.changeDetectorRef.detectChanges();
    expect(screen.getByText('command not found')).toBeTruthy();
  });

  it('renders denied tools as a plain line', async () => {
    await render(AiToolComponent, {
      inputs: { part: { ...base, state: 'output-denied' } },
    });
    expect(screen.getByText('Denied pnpm test')).toBeTruthy();
  });
});
