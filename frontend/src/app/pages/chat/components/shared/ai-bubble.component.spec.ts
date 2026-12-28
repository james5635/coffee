import { render } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiBubbleComponent } from './ai-bubble.component';

describe('AiBubbleComponent', () => {
  it('aligns the bubble to the end when requested', async () => {
    const { fixture } = await render(AiBubbleComponent, {
      inputs: { align: 'end', variant: 'muted' },
    });
    const host = fixture.nativeElement as HTMLElement;
    expect(host.classList.contains('flex')).toBe(true);
    expect(host.classList.contains('w-full')).toBe(true);
    expect(host.querySelector('.ml-auto')).toBeTruthy();
    expect(host.querySelector('[class*="bg-surface-100"]')).toBeTruthy();
  });

  it('fills the row so max-width is based on the content area rather than a shrink-wrapped host', async () => {
    const { fixture } = await render(AiBubbleComponent, { inputs: { align: 'end' } });
    const bubble = (fixture.nativeElement as HTMLElement).querySelector(
      '.max-w-\\[85\\%\\]',
    ) as HTMLElement;
    expect(bubble).toBeTruthy();
    expect(bubble.classList.contains('text-left')).toBe(true);
    expect(bubble.classList.contains('whitespace-pre-wrap')).toBe(true);
    expect(bubble.classList.contains('break-words')).toBe(true);
  });
});
