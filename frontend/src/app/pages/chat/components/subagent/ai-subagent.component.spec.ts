import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiSubagentComponent } from './ai-subagent.component';
import type { AiSubagentRun } from '../shared/ai-types';

const base: AiSubagentRun = {
  id: 's1',
  name: 'the research subagent',
  task: 'Find the cache bug',
  state: 'output-available',
  parts: [{ type: 'text', text: 'The cache is keyed on the commit SHA.' }],
};

describe('AiSubagentComponent', () => {
  it('shows Ran and the report for final output', async () => {
    await render(AiSubagentComponent, { inputs: { run: base, streaming: false } });
    expect(screen.getByText('Ran the research subagent')).toBeTruthy();
    expect(screen.getByText('The cache is keyed on the commit SHA.')).toBeTruthy();
  });

  it('shows Running for preliminary output while streaming', async () => {
    await render(AiSubagentComponent, {
      inputs: { run: { ...base, preliminary: true }, streaming: true },
    });
    expect(screen.getByText('Running the research subagent')).toBeTruthy();
  });
});
