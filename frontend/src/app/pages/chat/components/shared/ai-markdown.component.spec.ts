import { render, screen, waitFor } from '@testing-library/angular';
import { provideMarkdown } from 'ngx-markdown';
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

  it('renders GFM headings, emphasis, ordered lists, quotes, tables and code via ngx-markdown', async () => {
    const { fixture } = await render(AiMarkdownComponent, {
      providers: [...provideMarkdown()],
      inputs: {
        content: [
          '## Menu',
          '',
          '**Espresso** is *fresh* today.',
          '',
          '1. Order beans',
          '2. Grind',
          '',
          '> Check the grinder.',
          '',
          '| Drink | Price |',
          '| --- | --- |',
          '| Latte | 4.50 |',
          '',
          '```ts',
          'const price = 450;',
          '```',
        ].join('\n'),
      },
    });

    await waitFor(() => expect(screen.getByRole('heading', { name: 'Menu', level: 2 })).toBeTruthy());
    expect(screen.getByText('Espresso').tagName).toBe('STRONG');
    expect(screen.getByText('fresh').tagName).toBe('EM');
    expect(screen.getAllByRole('listitem').map((item) => item.textContent?.trim())).toEqual([
      'Order beans',
      'Grind',
    ]);
    expect(screen.getByText('Check the grinder.').closest('blockquote')).toBeTruthy();
    expect(screen.getByRole('table')).toBeTruthy();
    expect(screen.getByText('4.50').tagName).toBe('TD');
    expect(fixture.nativeElement.querySelector('pre code')).toBeTruthy();
  });

  it('sanitizes unsafe links and scripts from streamed responses', async () => {
    const { fixture } = await render(AiMarkdownComponent, {
      providers: [...provideMarkdown()],
      inputs: { content: '[click](javascript:alert(1))\n\n<script>alert(1)</script>' },
    });

    await waitFor(() => expect(fixture.nativeElement.querySelector('a')).toBeTruthy());
    // Angular's DomSanitizer neutralizes javascript: URLs with an unsafe: prefix.
    expect(fixture.nativeElement.querySelector('a').getAttribute('href')?.startsWith('unsafe:')).toBe(
      true,
    );
    expect(fixture.nativeElement.querySelector('script')).toBeNull();
  });

  it('renders streamed partial markdown without throwing', async () => {
    await render(AiMarkdownComponent, {
      providers: [...provideMarkdown()],
      inputs: { content: 'Streaming **bold** and `inline`' },
    });
    await waitFor(() => expect(screen.getByText('bold')).toBeTruthy());
    expect(screen.getByText('inline')).toBeTruthy();
  });
});
