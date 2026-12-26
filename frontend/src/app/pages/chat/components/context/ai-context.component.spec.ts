import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiContextComponent } from './ai-context.component';

describe('AiContextComponent', () => {
  it('computes percent and total from token usage', async () => {
    const { fixture } = await render(AiContextComponent, {
      inputs: { usage: { input: 8420, output: 1260, reasoning: 980, limit: 128000 } },
    });
    expect(screen.getByText('8% context')).toBeTruthy();
    expect(fixture.componentInstance.total()).toBe(10660);
    expect(fixture.componentInstance.percent()).toBe(8);
  });

  it('clamps percent at 100 when over the limit', async () => {
    const { fixture } = await render(AiContextComponent, {
      inputs: { usage: { input: 2000, output: 1000, limit: 1000 } },
    });
    expect(fixture.componentInstance.percent()).toBe(100);
  });
});
