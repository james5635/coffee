import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiPlanComponent } from './ai-plan.component';

describe('AiPlanComponent', () => {
  it('counts done steps and marks the active step running', async () => {
    await render(AiPlanComponent, {
      inputs: {
        streaming: true,
        plan: {
          title: 'Plan: migrate',
          steps: [
            { title: 'Install', status: 'done' },
            { title: 'Replace imports', status: 'running' },
            { title: 'Typecheck', status: 'pending' },
          ],
        },
      },
    });
    expect(screen.getByText('1 of 3 done')).toBeTruthy();
    expect(screen.getByText('Replace imports')).toBeTruthy();
  });
});
