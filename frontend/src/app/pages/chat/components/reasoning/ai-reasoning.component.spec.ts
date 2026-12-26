import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiReasoningComponent } from './ai-reasoning.component';

describe('AiReasoningComponent', () => {
  it('shows Thinking while running with empty text as a plain line', async () => {
    const { fixture } = await render(AiReasoningComponent, {
      inputs: { text: '', running: true },
    });
    expect(screen.getByText('Thinking')).toBeTruthy();
    expect(fixture.nativeElement.querySelector('p-accordion')).toBeNull();
  });

  it('shows Thought with duration when finished', async () => {
    await render(AiReasoningComponent, {
      inputs: { text: 'Checked the build log', running: false, duration: '5s' },
    });
    expect(screen.getByText('Thought')).toBeTruthy();
    expect(screen.getByText('for 5s')).toBeTruthy();
  });
});
