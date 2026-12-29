import { DestroyRef, signal } from '@angular/core';

/** Wait before showing a skeleton so fast fetches never flash one. */
export const SKELETON_DELAY_MS = 250;
/** Keep a visible skeleton up long enough to avoid a brief flicker. */
export const SKELETON_MIN_VISIBLE_MS = 400;

export interface DelayedLoading {
  readonly showSkeleton: ReturnType<typeof signal<boolean>>;
  start(): void;
  finish(): Promise<void>;
  dispose(): void;
}

/**
 * Delays showing a loading skeleton until `delayMs` has elapsed, and keeps it
 * visible for at least `minVisibleMs` once shown. Fast responses render the
 * real content directly; slow ones get a steady, non-flashing skeleton.
 */
export function createDelayedLoading(
  destroyRef: DestroyRef,
  delayMs = SKELETON_DELAY_MS,
  minVisibleMs = SKELETON_MIN_VISIBLE_MS,
): DelayedLoading {
  const showSkeleton = signal(false);
  let delayTimer: ReturnType<typeof setTimeout> | undefined;
  let minTimer: ReturnType<typeof setTimeout> | undefined;
  let finishResolve: (() => void) | undefined;
  let shownAt: number | null = null;

  function settleFinish(): void {
    const resolve = finishResolve;
    finishResolve = undefined;
    resolve?.();
  }

  function clearTimers(): void {
    if (delayTimer !== undefined) {
      clearTimeout(delayTimer);
      delayTimer = undefined;
    }
    if (minTimer !== undefined) {
      clearTimeout(minTimer);
      minTimer = undefined;
    }
    settleFinish();
  }

  function hideSkeleton(): void {
    shownAt = null;
    showSkeleton.set(false);
    settleFinish();
  }

  function start(): void {
    clearTimers();
    showSkeleton.set(false);
    delayTimer = setTimeout(() => {
      delayTimer = undefined;
      shownAt = Date.now();
      showSkeleton.set(true);
    }, delayMs);
  }

  function finish(): Promise<void> {
    clearTimers();
    const remaining = shownAt === null ? 0 : Math.max(0, minVisibleMs - (Date.now() - shownAt));
    if (remaining === 0) {
      hideSkeleton();
      return Promise.resolve();
    }
    return new Promise<void>((resolve) => {
      finishResolve = resolve;
      minTimer = setTimeout(() => {
        minTimer = undefined;
        hideSkeleton();
      }, remaining);
    });
  }

  function dispose(): void {
    clearTimers();
    hideSkeleton();
  }

  destroyRef.onDestroy(dispose);
  return { showSkeleton, start, finish, dispose };
}
