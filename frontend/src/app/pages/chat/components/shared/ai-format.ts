import type {
  AiMessage,
  AiPart,
  AiSource,
  AiStack,
  AiStackFrame,
  AiStatus,
  AiTestSuite,
  AiToolPart,
} from './ai-types';

export function formatTokens(value: number): string {
  if (value < 1000) {
    return String(value);
  }
  return `${(value / 1000).toFixed(1).replace(/\.0$/, '')}k`;
}

export function hostname(url: string): string {
  try {
    return new URL(url).hostname.replace(/^www\./, '');
  } catch {
    return url;
  }
}

export function messageText(message: AiMessage): string {
  return message.parts
    .filter((part): part is Extract<AiPart, { type: 'text' }> => part.type === 'text')
    .map((part) => part.text)
    .join('');
}

export function dedupeSources(sources: AiSource[]): AiSource[] {
  const seen = new Set<string>();
  return sources.filter((source) => {
    if (seen.has(source.url)) {
      return false;
    }
    seen.add(source.url);
    return true;
  });
}

export function countTests(suites: AiTestSuite[]): { total: number; failed: number; skipped: number } {
  const tests = suites.flatMap((suite) => suite.tests);
  return {
    total: tests.length,
    failed: tests.filter((test) => test.status === 'failed').length,
    skipped: tests.filter((test) => test.status === 'skipped').length,
  };
}

export function formatTestCounts(counts: { total: number; failed: number; skipped: number }): string {
  return [
    `${counts.total} tests`,
    counts.failed > 0 ? `${counts.failed} failed` : '',
    counts.skipped > 0 ? `${counts.skipped} skipped` : '',
  ]
    .filter(Boolean)
    .join(', ');
}

export function toolStatus(part: AiToolPart, streaming: boolean): AiStatus {
  switch (part.state) {
    case 'output-denied':
      return 'denied';
    case 'approval-responded':
      return part.approved === false ? 'denied' : streaming ? 'running' : 'error';
    case 'output-available':
      return 'success';
    case 'output-error':
      return 'error';
    case 'approval-requested':
      return 'pending';
    case 'input-streaming':
    case 'input-available':
      return streaming ? 'running' : 'error';
  }
}

export function parseStackFrames(stack: string): AiStack {
  const [error = '', ...lines] = stack.split('\n').map((line) => line.trim());
  const frames: AiStackFrame[] = lines.map((raw) => {
    const match = /^at (.+) \((.+):(\d+):(\d+)\)$/.exec(raw);
    return {
      raw,
      name: match?.[1],
      file: match?.[2],
      lineNumber: match?.[3],
      internal: raw.includes('node_modules') || raw.includes('node:'),
    };
  });
  return {
    error,
    appFrames: frames.filter((frame) => !frame.internal),
    internalFrames: frames.filter((frame) => frame.internal),
  };
}

export function formatDuration(seconds: number): string {
  return `${Math.max(0, Math.round(seconds))}s`;
}

export type AiInlineToken =
  | { kind: 'text'; text: string }
  | { kind: 'bold'; text: string }
  | { kind: 'code'; text: string }
  | { kind: 'link'; text: string; url: string };

export type AiMarkdownBlock =
  | { kind: 'paragraph'; text: string }
  | { kind: 'list'; items: string[] }
  | { kind: 'code'; language: string; code: string };

export function parseMarkdownBlocks(content: string): AiMarkdownBlock[] {
  const blocks: AiMarkdownBlock[] = [];
  const lines = content.split('\n');
  let i = 0;

  while (i < lines.length) {
    const fence = /^```(\w*)\s*$/.exec(lines[i].trim());
    if (fence) {
      const language = fence[1];
      const code: string[] = [];
      i++;
      while (i < lines.length && !/^```\s*$/.test(lines[i].trim())) {
        code.push(lines[i]);
        i++;
      }
      if (i < lines.length) {
        i++;
      }
      blocks.push({ kind: 'code', language, code: code.join('\n') });
      continue;
    }

    const paragraph: string[] = [];
    while (
      i < lines.length &&
      lines[i].trim() !== '' &&
      !/^```(\w*)\s*$/.test(lines[i].trim()) &&
      !/^[-*]\s+/.test(lines[i].trim())
    ) {
      paragraph.push(lines[i].trim());
      i++;
    }
    if (paragraph.length > 0) {
      blocks.push({ kind: 'paragraph', text: paragraph.join(' ') });
      continue;
    }

    if (/^[-*]\s+/.test(lines[i].trim())) {
      const items: string[] = [];
      while (i < lines.length && /^[-*]\s+/.test(lines[i].trim())) {
        items.push(lines[i].trim().replace(/^[-*]\s+/, ''));
        i++;
      }
      blocks.push({ kind: 'list', items });
      continue;
    }
    i++;
  }
  return blocks;
}

export function parseInline(text: string): AiInlineToken[] {
  const tokens: AiInlineToken[] = [];
  const pattern = /(\*\*[^*]+\*\*|`[^`]+`|\[[^\]]+\]\((https?:\/\/[^\s)]+)\))/g;
  let last = 0;
  for (const match of text.matchAll(pattern)) {
    const index = match.index ?? 0;
    if (index > last) {
      tokens.push({ kind: 'text', text: text.slice(last, index) });
    }
    const raw = match[0];
    if (raw.startsWith('**')) {
      tokens.push({ kind: 'bold', text: raw.slice(2, -2) });
    } else if (raw.startsWith('`')) {
      tokens.push({ kind: 'code', text: raw.slice(1, -1) });
    } else {
      const link = /^\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)$/.exec(raw);
      if (link) {
        tokens.push({ kind: 'link', text: link[1], url: link[2] });
      } else {
        tokens.push({ kind: 'text', text: raw });
      }
    }
    last = index + raw.length;
  }
  if (last < text.length) {
    tokens.push({ kind: 'text', text: text.slice(last) });
  }
  return tokens;
}
