import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiTaskComponent } from './ai-task.component';

describe('AiTaskComponent', () => {
  it('reports running while a step runs and error when a step failed', async () => {
    const { fixture } = await render(AiTaskComponent, {
      inputs: {
        streaming: true,
        task: { title: 'Updating metadata', steps: [{ title: 'Edit layout', status: 'running' }] },
      },
    });
    expect(fixture.componentInstance.status()).toBe('running');
    expect(screen.getByText('Edit layout')).toBeTruthy();

    await fixture.componentRef.setInput('task', {
      title: 'Failed to update',
      steps: [{ title: 'Edit layout', status: 'error' }],
    });
    fixture.changeDetectorRef.detectChanges();
    expect(fixture.componentInstance.status()).toBe('error');
  });
});
