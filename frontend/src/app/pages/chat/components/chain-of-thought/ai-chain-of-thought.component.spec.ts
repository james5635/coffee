import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiChainOfThoughtComponent } from './ai-chain-of-thought.component';
import type { AiToolPart } from '../shared/ai-types';

const steps: AiToolPart[] = [
  {
    id: '1', name: 'readBuildLog', label: 'readBuildLog', state: 'output-available',
    input: { deployment: 'dpl_8Kx2' }, output: { log: 'images 3m 52s' },
  },
  {
    id: '2', name: 'searchWeb', label: 'searchWeb', state: 'output-error',
    input: { query: 'image cache key' }, errorText: 'timeout',
  },
];

describe('AiChainOfThoughtComponent', () => {
  it('summarizes step count and failures', async () => {
    await render(AiChainOfThoughtComponent, {
      inputs: { steps, streaming: false, answering: true },
    });
    expect(screen.getByText('Researched in 2 steps, 1 failed')).toBeTruthy();
  });

  it('shows Researching while steps run', async () => {
    await render(AiChainOfThoughtComponent, {
      inputs: { steps, streaming: true, answering: false },
    });
    expect(screen.getByText('Researching')).toBeTruthy();
  });
});
