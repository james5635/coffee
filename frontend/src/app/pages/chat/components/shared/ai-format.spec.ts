import { describe, expect, it } from 'vitest';
import {
  countTests,
  dedupeSources,
  formatTestCounts,
  formatTokens,
  hostname,
  messageText,
  parseStackFrames,
  toolStatus,
} from './ai-format';
import type { AiMessage, AiToolPart } from './ai-types';

describe('ai-format', () => {
  it('formats tokens and hostnames', () => {
    expect(formatTokens(8420)).toBe('8.4k');
    expect(formatTokens(999)).toBe('999');
    expect(hostname('https://docs.astro.build/en/')).toBe('docs.astro.build');
    expect(hostname('not-a-url')).toBe('not-a-url');
  });

  it('dedupes sources by url', () => {
    expect(
      dedupeSources([{ url: 'https://a.test' }, { url: 'https://a.test' }, { url: 'https://b.test' }]),
    ).toHaveLength(2);
  });

  it('extracts message text from parts', () => {
    const message: AiMessage = {
      id: '1',
      role: 'assistant',
      parts: [
        { type: 'text', text: 'Hello ' },
        { type: 'reasoning', text: 'hidden' },
        { type: 'text', text: 'world' },
      ],
    };
    expect(messageText(message)).toBe('Hello world');
  });

  it('maps tool states to statuses', () => {
    const base: AiToolPart = { id: '1', name: 'run', label: 'run', state: 'input-available' };
    expect(toolStatus(base, true)).toBe('running');
    expect(toolStatus(base, false)).toBe('error');
    expect(toolStatus({ ...base, state: 'output-available' }, false)).toBe('success');
    expect(toolStatus({ ...base, state: 'output-error' }, false)).toBe('error');
    expect(toolStatus({ ...base, state: 'output-denied' }, false)).toBe('denied');
    expect(toolStatus({ ...base, state: 'approval-requested' }, true)).toBe('pending');
  });

  it('counts tests and parses stack frames', () => {
    const counts = countTests([
      { name: 'a', tests: [{ name: 't1', status: 'passed' }, { name: 't2', status: 'failed' }] },
    ]);
    expect(formatTestCounts(counts)).toBe('2 tests, 1 failed');
    const stack = parseStackFrames(
      'TypeError: bad\n    at seed (app/seed.ts:27:34)\n    at load (node:internal/modules:10:1)',
    );
    expect(stack.error).toBe('TypeError: bad');
    expect(stack.appFrames).toHaveLength(1);
    expect(stack.appFrames[0].file).toBe('app/seed.ts');
    expect(stack.internalFrames).toHaveLength(1);
  });
});
