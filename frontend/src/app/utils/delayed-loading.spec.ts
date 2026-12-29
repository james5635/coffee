import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createDelayedLoading } from './delayed-loading';

function setup() {
  const destroyCallbacks: Array<() => void> = [];
  const destroyRef = { onDestroy: (cb: () => void) => destroyCallbacks.push(cb) };
  const loading = createDelayedLoading(destroyRef as never);
  return { loading, destroy: () => destroyCallbacks.forEach((cb) => cb()) };
}

describe('createDelayedLoading', () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it('never shows a skeleton when data arrives before the delay', async () => {
    const { loading } = setup();
    loading.start();
    vi.advanceTimersByTime(249);
    expect(loading.showSkeleton()).toBe(false);

    const done = loading.finish();
    await expect(done).resolves.toBeUndefined();
    expect(loading.showSkeleton()).toBe(false);
  });

  it('shows the skeleton after the delay and enforces a minimum visible time', async () => {
    const { loading } = setup();
    loading.start();
    vi.advanceTimersByTime(250);
    expect(loading.showSkeleton()).toBe(true);

    // Data arrives 50ms later: skeleton must stay up for another 350ms.
    vi.advanceTimersByTime(50);
    let settled = false;
    const done = loading.finish().then(() => {
      settled = true;
    });
    await Promise.resolve();
    expect(loading.showSkeleton()).toBe(true);
    expect(settled).toBe(false);

    vi.advanceTimersByTime(349);
    await Promise.resolve();
    expect(loading.showSkeleton()).toBe(true);
    expect(settled).toBe(false);

    vi.advanceTimersByTime(1);
    await done;
    expect(settled).toBe(true);
    expect(loading.showSkeleton()).toBe(false);
  });

  it('hides the skeleton immediately when it was visible long enough', async () => {
    const { loading } = setup();
    loading.start();
    vi.advanceTimersByTime(700);
    expect(loading.showSkeleton()).toBe(true);

    await loading.finish();
    expect(loading.showSkeleton()).toBe(false);
  });

  it('cancels a pending minimum timer when a new fetch starts', async () => {
    const { loading, destroy } = setup();
    loading.start();
    vi.advanceTimersByTime(260);
    let firstFinished = false;
    const first = loading.finish().then(() => {
      firstFinished = true;
    });
    await Promise.resolve();

    loading.start();
    await first;
    expect(firstFinished).toBe(true);
    expect(loading.showSkeleton()).toBe(false);

    destroy();
    vi.advanceTimersByTime(1000);
    expect(loading.showSkeleton()).toBe(false);
  });
});
