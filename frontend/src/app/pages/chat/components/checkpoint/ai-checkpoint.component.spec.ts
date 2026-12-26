import { fireEvent, render, screen } from '@testing-library/angular';
import { describe, expect, it, vi } from 'vitest';
import { AiCheckpointComponent } from './ai-checkpoint.component';

describe('AiCheckpointComponent', () => {
  it('shows restore only when canRestore and emits restore', async () => {
    const restore = vi.fn();
    await render(AiCheckpointComponent, {
      inputs: { label: 'Button renamed', canRestore: true },
      on: { restore },
    });
    fireEvent.click(screen.getByLabelText('Restore to Button renamed'));
    expect(restore).toHaveBeenCalledTimes(1);
  });

  it('hides restore for the latest checkpoint', async () => {
    await render(AiCheckpointComponent, {
      inputs: { label: 'Current', canRestore: false },
    });
    expect(screen.queryByLabelText('Restore to Current')).toBeNull();
  });
});
