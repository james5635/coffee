import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiMarkdownComponent } from './ai-markdown.component';
import { parseInline, parseMarkdownBlocks } from './ai-format';

describe('AiMarkdownComponent and formatting helpers', () => {
  it('parses paragraphs, lists and fenced code', () => {
    const blocks = parseMarkdownBlocks('Intro\n\n- one\n- two\n\n```ts\nconst a = 1;\n```');
    expect(blocks.map((b) => b.kind)).toEqual(['paragraph', 'list', 'code']);
  });

  it('parses bold, inline code and safe http links only', () => {
    expect(parseInline('Use **bold**, `code` and [docs](https://example.com).')).toEqual([
      { kind: 'text', text: 'Use ' },
      { kind: 'bold', text: 'bold' },
      { kind: 'text', text: ', ' },
      { kind: 'code', text: 'code' },
      { kind: 'text', text: ' and ' },
      { kind: 'link', text: 'docs', url: 'https://example.com' },
      { kind: 'text', text: '.' },
    ]);
  });

  it('renders streamed partial markdown without throwing', async () => {
    await render(AiMarkdownComponent, {
      inputs: { content: 'Streaming **bold** and `inline`' },
    });
    expect(screen.getByText('bold')).toBeTruthy();
    expect(screen.getByText('inline')).toBeTruthy();
  });
});
