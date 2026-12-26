import { fireEvent, render, screen } from '@testing-library/angular';
import { describe, expect, it, vi } from 'vitest';
import { AiChatComponent } from './ai-chat.component';
import type { AiMessage } from '../shared/ai-types';

const messages: AiMessage[] = [
  { id: 'u1', role: 'user', parts: [{ type: 'text', text: 'Add dark mode' }] },
  { id: 'a1', role: 'assistant', parts: [{ type: 'text', text: 'Added **ModeToggle**.' }] },
];

describe('AiChatComponent', () => {
  it('shows the empty state and forwards sent prompts', async () => {
    const send = vi.fn();
    await render(AiChatComponent, {
      inputs: { messages: [], suggestions: ['Fix build'] },
      on: { send },
    });
    expect(screen.getByText('The agent can read your code, run commands and make changes.')).toBeTruthy();
    fireEvent.click(screen.getByText('Fix build'));
    expect(send).toHaveBeenCalledWith({ text: 'Fix build', attachments: [] });
  });

  it('renders the thread and marks user messages as scroll anchors', async () => {
    const { fixture } = await render(AiChatComponent, { inputs: { messages } });
    expect(screen.getByText('Add dark mode')).toBeTruthy();
    expect(screen.getByText('ModeToggle')).toBeTruthy();
    expect(fixture.nativeElement.querySelector('[data-scroll-anchor="true"]')).toBeTruthy();
    expect(fixture.componentInstance.revision()).toBeGreaterThan(0);
  });

  it('disables reset while streaming', async () => {
    await render(AiChatComponent, { inputs: { messages, status: 'streaming' } });
    expect((screen.getByLabelText('Reset conversation').closest('button') as HTMLButtonElement).disabled).toBe(true);
  });
});
