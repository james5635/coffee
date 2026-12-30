import { describe, expect, it } from 'vitest';
import { avatarColor } from './avatar';

describe('avatarColor', () => {
  it('is deterministic for the same user id', () => {
    expect(avatarColor('opaque-user-1')).toBe(avatarColor('opaque-user-1'));
    expect(avatarColor(42)).toBe(avatarColor('42'));
  });

  it('varies pseudo-randomly across user ids', () => {
    const colors = new Set(Array.from({ length: 100 }, (_, i) => avatarColor(`user-${i}`)));
    expect(colors.size).toBeGreaterThan(3);
  });

  it('uses a stable fallback when no user id is available', () => {
    expect(avatarColor(null)).toBe(avatarColor(undefined));
    expect(avatarColor('')).toBe(avatarColor(null));
  });
});
