import { render } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiBubbleComponent } from './ai-bubble.component';

describe('AiBubbleComponent', () => {
  it('aligns the bubble to the end when requested', async () => {
    const fixture = await render(AiBubbleComponent, {
      inputs: { align: 'end', variant: 'muted' },
    });
    expect(fixture.container.querySelector('.ml-auto')).toBeTruthy();
    expect(fixture.container.querySelector('[class*="bg-surface-100"]')).toBeTruthy();
  });
});
