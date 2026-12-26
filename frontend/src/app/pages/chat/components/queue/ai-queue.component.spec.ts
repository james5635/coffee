import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiQueueComponent } from './ai-queue.component';

describe('AiQueueComponent', () => {
  it('splits todos into to-do and completed sections', async () => {
    await render(AiQueueComponent, {
      inputs: {
        streaming: true,
        todos: [
          { content: 'Read theme', status: 'completed' },
          { content: 'Add toggle', status: 'in_progress' },
          { content: 'Check contrast', status: 'pending' },
        ],
      },
    });
    expect(screen.getByText('2 to do')).toBeTruthy();
    expect(screen.getByText('1 completed')).toBeTruthy();
    expect(screen.getByText('Add toggle')).toBeTruthy();
  });
});
