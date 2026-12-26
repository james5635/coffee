import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiModelSelectorComponent } from './ai-model-selector.component';

const providers = [
  { id: 'gpt-5', name: 'GPT-5', group: 'OpenAI' },
  { id: 'claude', name: 'Claude', group: 'Anthropic' },
];
const efforts = [
  { id: 'low' as const, name: 'Low' },
  { id: 'medium' as const, name: 'Medium' },
];

describe('AiModelSelectorComponent', () => {
  it('groups models by provider and shows the current selection', async () => {
    await render(AiModelSelectorComponent, {
      inputs: { providers, efforts, model: 'gpt-5', effort: 'medium' },
    });
    expect(screen.getByLabelText('Model: GPT-5')).toBeTruthy();
    expect(screen.getByLabelText('Effort: Medium')).toBeTruthy();
  });

  it('hides the effort menu when requested', async () => {
    await render(AiModelSelectorComponent, {
      inputs: { providers, efforts, showEffort: false },
    });
    expect(screen.queryByLabelText(/Effort:/)).toBeNull();
  });
});
