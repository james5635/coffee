/**
 * Deterministic pseudo-random avatar background color derived from a user's ID.
 * Palette uses dark, saturated warm tones so white initials stay legible
 * (DESIGN.md: Warm-Neutral / Brewed Honey).
 */
const AVATAR_COLORS = [
  '#b45309', // Honey 700
  '#92400e', // Honey 800
  '#065f46', // Sage
  '#7c2d12', // deep terracotta
  '#57534e', // Roast 600
  '#9a3412', // orange 800
  '#713f12', // yellow 900
  '#831843', // rose 900
  '#3f6212', // lime 900
  '#115e59', // teal 900
] as const;

/** FNV-1a 32-bit hash of the user identifier. */
function hashUserId(value: string): number {
  let hash = 2166136261;
  for (let i = 0; i < value.length; i++) {
    hash ^= value.charCodeAt(i);
    hash = Math.imul(hash, 16777619);
  }
  return hash >>> 0;
}

/** Returns a stable background color for the given user ID (or a fallback key). */
export function avatarColor(userId: string | number | null | undefined): string {
  const key =
    userId === null || userId === undefined || userId === '' ? 'anonymous' : String(userId);
  return AVATAR_COLORS[hashUserId(key) % AVATAR_COLORS.length];
}
