import { fireEvent, render, screen } from '@testing-library/angular';
import { describe, expect, it, vi } from 'vitest';
import { AiScrollContainerComponent } from './ai-scroll-container.component';

describe('AiScrollContainerComponent', () => {
  it('shows a jump button when the user has scrolled up and emits on click', async () => {
    const jumpToBottom = vi.fn();
    const { fixture } = await render(AiScrollContainerComponent, {
      inputs: { empty: false },
      on: { jumpToBottom },
    });
    fixture.componentInstance.atBottom.set(false);
    fixture.changeDetectorRef.detectChanges();
    fireEvent.click(screen.getByLabelText('Jump to latest message'));
    expect(jumpToBottom).toHaveBeenCalledTimes(1);
    expect(fixture.componentInstance.atBottom()).toBe(true);
  });
});
