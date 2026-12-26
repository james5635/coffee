import { fireEvent, render, screen } from '@testing-library/angular';
import { describe, expect, it, vi } from 'vitest';
import { AiCodeBlockComponent } from './ai-code-block.component';

describe('AiCodeBlockComponent', () => {
  it('renders code and emits copied when clipboard succeeds', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    });
    const copied = vi.fn();
    const { fixture } = await render(AiCodeBlockComponent, {
      inputs: { code: 'pnpm build', language: 'bash' },
      on: { copied },
    });
    expect(screen.getByText('pnpm build')).toBeTruthy();
    fireEvent.click(screen.getByLabelText('Copy code'));
    await Promise.resolve();
    expect(writeText).toHaveBeenCalledWith('pnpm build');
    expect(copied).toHaveBeenCalledTimes(1);
    expect(fixture.componentInstance.copyState()).toBe('copied');
  });

  it('renders line numbers when requested', async () => {
    await render(AiCodeBlockComponent, {
      inputs: { code: 'one\ntwo', lineNumbers: true },
    });
    expect(screen.getByText('1')).toBeTruthy();
    expect(screen.getByText('2')).toBeTruthy();
  });
});
