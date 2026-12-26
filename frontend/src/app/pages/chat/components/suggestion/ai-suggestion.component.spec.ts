import { fireEvent, render, screen } from '@testing-library/angular';
import { describe, expect, it, vi } from 'vitest';
import { AiSuggestionComponent } from './ai-suggestion.component';

describe('AiSuggestionComponent', () => {
  it('emits the selected prompt', async () => {
    const select = vi.fn();
    await render(AiSuggestionComponent, {
      inputs: { suggestions: ['Fix build', 'Add tests'] },
      on: { select },
    });
    fireEvent.click(screen.getByText('Fix build'));
    expect(select).toHaveBeenCalledWith('Fix build');
  });

  it('disables all suggestions when disabled', async () => {
    await render(AiSuggestionComponent, {
      inputs: { suggestions: ['Fix build'], disabled: true },
    });
    expect((screen.getByText('Fix build').closest('button') as HTMLButtonElement).disabled).toBe(true);
  });
});
