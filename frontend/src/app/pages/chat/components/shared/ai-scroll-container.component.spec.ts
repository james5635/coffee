import { fireEvent, render, screen } from '@testing-library/angular';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { AiScrollContainerComponent } from './ai-scroll-container.component';

describe('AiScrollContainerComponent', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('follows content that grows after render, such as async markdown', async () => {
    let onResize: ResizeObserverCallback | undefined;
    const observe = vi.fn();
    const disconnect = vi.fn();
    class ResizeObserverStub {
      constructor(callback: ResizeObserverCallback) {
        onResize = callback;
      }
      observe = observe;
      disconnect = disconnect;
    }
    vi.stubGlobal('ResizeObserver', ResizeObserverStub);

    const { fixture } = await render(AiScrollContainerComponent, { inputs: { revision: 1 } });
    const viewport = screen.getByRole('log', { name: 'Conversation' });
    let height = 300;
    Object.defineProperty(viewport, 'scrollHeight', { configurable: true, get: () => height });
    Object.defineProperty(viewport, 'clientHeight', { configurable: true, value: 300 });

    // The markdown renderer sets innerHTML asynchronously after the last revision.
    height = 600;
    onResize?.([], {} as ResizeObserver);
    fixture.detectChanges();

    expect(observe).toHaveBeenCalled();
    expect(viewport.scrollTop).toBe(600);
    expect(disconnect).not.toHaveBeenCalled();
    fixture.destroy();
    expect(disconnect).toHaveBeenCalledTimes(1);
  });

  it('does not follow async growth when the user has scrolled up', async () => {
    let onResize: ResizeObserverCallback | undefined;
    class ResizeObserverStub {
      constructor(callback: ResizeObserverCallback) {
        onResize = callback;
      }
      observe = vi.fn();
      disconnect = vi.fn();
    }
    vi.stubGlobal('ResizeObserver', ResizeObserverStub);

    const { fixture } = await render(AiScrollContainerComponent, { inputs: { revision: 1 } });
    const viewport = screen.getByRole('log', { name: 'Conversation' });
    Object.defineProperty(viewport, 'scrollHeight', { configurable: true, value: 600 });
    Object.defineProperty(viewport, 'clientHeight', { configurable: true, value: 300 });
    viewport.scrollTop = 0;
    fireEvent.scroll(viewport);

    onResize?.([], {} as ResizeObserver);
    fixture.detectChanges();

    expect(viewport.scrollTop).toBe(0);
    expect(screen.getByLabelText('Jump to latest message')).toBeTruthy();
  });

  it('follows new content when the revision advances while at the bottom', async () => {
    const { fixture } = await render(AiScrollContainerComponent, { inputs: { revision: 0 } });
    const viewport = screen.getByRole('log', { name: 'Conversation' });
    Object.defineProperty(viewport, 'scrollHeight', { configurable: true, value: 1000 });
    Object.defineProperty(viewport, 'clientHeight', { configurable: true, value: 300 });

    fixture.componentRef.setInput('revision', 1);
    await fixture.whenStable();

    expect(viewport.scrollTop).toBe(1000);
  });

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
