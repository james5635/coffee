import { reportPeriod } from './report-period';

describe('reportPeriod', () => {
  it('anchors "today" at shop-local midnight, not the UTC/browser date', () => {
    // 2026-12-17T18:30Z is 2026-12-18 01:30 in Asia/Phnom_Penh (UTC+7),
    // so the shop's today starts on Dec 18 there even though the UTC date
    // is still Dec 17. A browser-midnight calculation would start at
    // 2026-12-17T00:00:00Z instead.
    const [start, end] = reportPeriod('today', new Date('2026-12-17T18:30:00Z'), 'Asia/Phnom_Penh');
    expect(start).toBe('2026-12-17T17:00:00.000Z'); // Dec 18 00:00 +07:00
    expect(end).toBe('2026-12-18T17:00:00.000Z'); // Dec 19 00:00 +07:00
  });

  it('returns the full shop calendar day for "today"', () => {
    const [start, end] = reportPeriod('today', new Date('2026-12-18T02:00:00Z'), 'Asia/Phnom_Penh');
    expect(start).toBe('2026-12-17T17:00:00.000Z');
    expect(end).toBe('2026-12-18T17:00:00.000Z');
  });

  it('covers the trailing 7 shop calendar days ending today', () => {
    const [start, end] = reportPeriod('7', new Date('2026-12-17T18:30:00Z'), 'Asia/Phnom_Penh');
    expect(start).toBe('2026-12-11T17:00:00.000Z'); // Dec 12 00:00 +07:00
    expect(end).toBe('2026-12-18T17:00:00.000Z');
  });

  it('covers the trailing 30 shop calendar days ending today', () => {
    const [start, end] = reportPeriod('30', new Date('2026-12-17T18:30:00Z'), 'Asia/Phnom_Penh');
    expect(start).toBe('2026-11-18T17:00:00.000Z'); // Nov 19 00:00 +07:00
    expect(end).toBe('2026-12-18T17:00:00.000Z');
  });

  it('handles a DST-observing shop timezone', () => {
    // Nov 3 2026, 12:00Z is 13:00 CET (UTC+1) in Berlin.
    const [start, end] = reportPeriod('today', new Date('2026-11-03T12:00:00Z'), 'Europe/Berlin');
    expect(start).toBe('2026-11-02T23:00:00.000Z'); // Nov 3 00:00 +01:00
    expect(end).toBe('2026-11-03T23:00:00.000Z'); // Nov 4 00:00 +01:00
  });

  it('handles a window spanning a DST transition', () => {
    // US spring forward: 2026-03-08 02:00 EST -> EDT. Shop today is
    // Mar 9 (EDT, UTC-4); the 7-day window starts Mar 3, still EST.
    const [start, end] = reportPeriod('7', new Date('2026-03-09T12:00:00Z'), 'America/New_York');
    expect(start).toBe('2026-03-03T05:00:00.000Z'); // Mar 3 00:00 -05:00
    expect(end).toBe('2026-03-10T04:00:00.000Z'); // Mar 10 00:00 -04:00
  });

  it('falls back to UTC for an unknown timezone', () => {
    const [start, end] = reportPeriod('today', new Date('2026-12-18T12:00:00Z'), 'Mars/Olympus');
    expect(start).toBe('2026-12-18T00:00:00.000Z');
    expect(end).toBe('2026-12-19T00:00:00.000Z');
  });
});
