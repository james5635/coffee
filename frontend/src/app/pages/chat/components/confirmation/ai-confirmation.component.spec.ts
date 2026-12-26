import { fireEvent, render, screen } from '@testing-library/angular';
import { describe, expect, it, vi } from 'vitest';
import { AiConfirmationComponent } from './ai-confirmation.component';

describe('AiConfirmationComponent', () => {
  it('emits approve and deny', async () => {
    const approve = vi.fn();
    const deny = vi.fn();
    await render(AiConfirmationComponent, {
      inputs: { title: 'Run rm -rf dist?', description: 'The command runs in this project.' },
      on: { approve, deny },
    });
    fireEvent.click(screen.getByText('Approve'));
    fireEvent.click(screen.getByText('Deny'));
    expect(approve).toHaveBeenCalledTimes(1);
    expect(deny).toHaveBeenCalledTimes(1);
  });
});
