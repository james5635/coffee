/**
 * Report period bounds in the shop timezone.
 *
 * The backend anchors "today" (and the cashier's today-only limit) at
 * shop-local midnight, so the frontend must do the same: deriving bounds
 * from the browser's local midnight shifts the period for staff whose
 * browser timezone differs from the shop's, and can push a cashier's
 * request outside the shop's today. Bounds are returned as `[start, end)`
 * ISO instants, matching BR-RPT-01.
 */

export type ReportRange = 'today' | '7' | '30';

const DAYS_BACK: Record<ReportRange, number> = {
  today: 0,
  '7': 6,
  '30': 29,
};

interface ZoneParts {
  year: number;
  month: number;
  day: number;
  hour: number;
  minute: number;
  second: number;
}

function partsInZone(instantMs: number, timeZone: string): ZoneParts {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hourCycle: 'h23',
  }).formatToParts(new Date(instantMs));
  const value = (type: Intl.DateTimeFormatPartTypes) =>
    Number(parts.find((part) => part.type === type)?.value ?? 0);
  return {
    year: value('year'),
    month: value('month'),
    day: value('day'),
    hour: value('hour'),
    minute: value('minute'),
    second: value('second'),
  };
}

/** Offset of `timeZone` from UTC at `instantMs`, in milliseconds. */
function zoneOffsetMs(instantMs: number, timeZone: string): number {
  const parts = partsInZone(instantMs, timeZone);
  const wallAsUtc = Date.UTC(parts.year, parts.month - 1, parts.day, parts.hour, parts.minute, parts.second);
  return wallAsUtc - Math.floor(instantMs / 1000) * 1000;
}

/** The UTC instant of local midnight for a shop calendar date. */
function zonedMidnightMs(year: number, month: number, day: number, timeZone: string): number {
  const guess = Date.UTC(year, month - 1, day);
  // Refine once: the offset at the guess can differ from the offset at
  // midnight itself when a DST transition falls on that date.
  return guess - zoneOffsetMs(guess - zoneOffsetMs(guess, timeZone), timeZone);
}

function isValidTimeZone(timeZone: string): boolean {
  if (!timeZone) {
    return false;
  }
  try {
    new Intl.DateTimeFormat('en-US', { timeZone });
    return true;
  } catch {
    return false;
  }
}

/**
 * Returns the `[start, end)` ISO instants for `range` as full shop-calendar
 * days ending on the shop's today: `today` is one day, `7` the trailing
 * seven, `30` the trailing thirty. An unrecognised timezone falls back
 * to UTC, mirroring the backend's handling of invalid shop settings.
 */
export function reportPeriod(range: ReportRange, now: Date, timeZone: string): [string, string] {
  const zone = isValidTimeZone(timeZone) ? timeZone : 'UTC';
  const today = partsInZone(now.getTime(), zone);
  const startDay = new Date(Date.UTC(today.year, today.month - 1, today.day - DAYS_BACK[range]));
  const endDay = new Date(Date.UTC(today.year, today.month - 1, today.day + 1));
  return [
    new Date(
      zonedMidnightMs(startDay.getUTCFullYear(), startDay.getUTCMonth() + 1, startDay.getUTCDate(), zone),
    ).toISOString(),
    new Date(zonedMidnightMs(endDay.getUTCFullYear(), endDay.getUTCMonth() + 1, endDay.getUTCDate(), zone)).toISOString(),
  ];
}
