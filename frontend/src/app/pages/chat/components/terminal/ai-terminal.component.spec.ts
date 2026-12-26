import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiTerminalComponent } from './ai-terminal.component';

describe('AiTerminalComponent', () => {
  it('shows running status while output streams', async () => {
    await render(AiTerminalComponent, {
      inputs: { command: 'pnpm build', output: 'Compiling...', running: true },
    });
    expect(screen.getByText('Running pnpm build')).toBeTruthy();
    expect(screen.getByText('Compiling...')).toBeTruthy();
  });

  it('reports non-zero exit codes as errors', async () => {
    await render(AiTerminalComponent, {
      inputs: { command: 'pnpm lint', output: '2 errors', exitCode: 1, running: false },
    });
    expect(screen.getByText('pnpm lint exited with code 1')).toBeTruthy();
  });
});
