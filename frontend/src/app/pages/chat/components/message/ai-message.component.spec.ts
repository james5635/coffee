import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { provideMarkdown } from 'ngx-markdown';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AiMessageComponent } from './ai-message.component';
import type { AiMessage } from '../shared/ai-types';
import { stubChatMarkdownGlobals } from '../shared/chat-markdown.testing';

const user: AiMessage = {
  id: 'u1',
  role: 'user',
  parts: [{ type: 'text', text: 'Add dark mode' }],
};

const assistant: AiMessage = {
  id: 'a1',
  role: 'assistant',
  parts: [
    { type: 'reasoning', text: 'Check theme setup', duration: '5s' },
    { type: 'text', text: 'Added **ModeToggle** to the header.' },
    { type: 'source', url: 'https://example.com/docs', title: 'Docs' },
  ],
};

describe('AiMessageComponent', () => {
  beforeEach(stubChatMarkdownGlobals);
  it('renders a user bubble with copy and edit actions', async () => {
    const edit = vi.fn();
    await render(AiMessageComponent, {
      providers: [...provideMarkdown()],
      inputs: { message: user },
      on: { edit },
    });
    expect(screen.getByText('Add dark mode')).toBeTruthy();
    fireEvent.click(screen.getByLabelText('Edit'));
    expect(edit).toHaveBeenCalledTimes(1);
  });

  it('renders reasoning, markdown and sources for assistant turns', async () => {
    await render(AiMessageComponent, {
      providers: [...provideMarkdown()],
      inputs: { message: assistant },
    });
    expect(screen.getByText('Thought')).toBeTruthy();
    await waitFor(() => expect(screen.getByText('ModeToggle')).toBeTruthy());
    expect(screen.getByText('Used 1 sources')).toBeTruthy();
  });

  it('toggles feedback and emits the new value', async () => {
    const feedback = vi.fn();
    await render(AiMessageComponent, {
      providers: [...provideMarkdown()],
      inputs: { message: assistant },
      on: { feedback },
    });
    fireEvent.click(screen.getByLabelText('Good response'));
    expect(feedback).toHaveBeenCalledWith('like');
    fireEvent.click(screen.getByLabelText('Good response'));
    expect(feedback).toHaveBeenLastCalledWith(null);
  });
});
