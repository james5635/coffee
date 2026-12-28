import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { provideMarkdown } from 'ngx-markdown';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AiChatComponent } from './ai-chat.component';
import type { AiMessage } from '../shared/ai-types';
import { stubChatMarkdownGlobals } from '../shared/chat-markdown.testing';

const messages: AiMessage[] = [
  { id: 'u1', role: 'user', parts: [{ type: 'text', text: 'Add dark mode' }] },
  { id: 'a1', role: 'assistant', parts: [{ type: 'text', text: 'Added **ModeToggle**.' }] },
];

describe('AiChatComponent', () => {
  beforeEach(stubChatMarkdownGlobals);
  it('centers the prompt input in the empty state and forwards sent prompts', async () => {
    const send = vi.fn();
    const { fixture } = await render(AiChatComponent, {
      providers: [...provideMarkdown()],
      inputs: { messages: [], suggestions: ['Fix build'] },
      on: { send },
    });
    const host = fixture.nativeElement as HTMLElement;
    const centered = host.querySelector('.justify-center') as HTMLElement;
    expect(
      screen.getByText('The agent can read your code, run commands and make changes.'),
    ).toBeTruthy();
    expect(centered).toBeTruthy();
    expect(centered.querySelector('app-ai-prompt-input')).toBeTruthy();
    expect(host.querySelector('footer')).toBeNull();
    fireEvent.click(screen.getByText('Fix build'));
    expect(send).toHaveBeenCalledWith({ text: 'Fix build', attachments: [] });
  });

  it('keeps the conversation viewport bounded so only the message list scrolls', async () => {
    const { fixture } = await render(AiChatComponent, {
      providers: [...provideMarkdown()],
      inputs: { messages },
    });
    const root = fixture.nativeElement.firstElementChild as HTMLElement;
    const messagesWrapper = root.firstElementChild as HTMLElement;
    const viewport = screen.getByRole('log', { name: 'Conversation' });
    const footer = root.querySelector('footer') as HTMLElement;
    expect(root.classList.contains('h-full')).toBe(true);
    expect(root.classList.contains('overflow-hidden')).toBe(true);
    expect(root.classList.contains('bg-surface-0')).toBe(false);
    expect(root.classList.contains('dark:bg-surface-950')).toBe(false);
    expect(messagesWrapper.classList.contains('flex')).toBe(true);
    expect(messagesWrapper.classList.contains('flex-col')).toBe(true);
    expect(messagesWrapper.classList.contains('min-h-0')).toBe(true);
    expect(messagesWrapper.classList.contains('flex-1')).toBe(true);
    expect(messagesWrapper.classList.contains('px-6')).toBe(false);
    expect(viewport.classList.contains('overflow-y-auto')).toBe(true);
    expect(viewport.classList.contains('px-6')).toBe(false);
    const messageList = viewport.firstElementChild as HTMLElement;
    expect(messageList.classList.contains('max-w-5xl')).toBe(true);
    expect(messageList.classList.contains('px-6')).toBe(true);
    expect(messageList.classList.contains('md:px-10')).toBe(true);
    expect(footer.classList.contains('shrink-0')).toBe(true);
    expect(footer.classList.contains('px-6')).toBe(false);
    expect((footer.firstElementChild as HTMLElement).classList.contains('max-w-5xl')).toBe(true);
  });

  it('renders the thread and marks user messages as scroll anchors', async () => {
    const { fixture } = await render(AiChatComponent, {
      providers: [...provideMarkdown()],
      inputs: { messages },
    });
    expect(screen.getByText('Add dark mode')).toBeTruthy();
    await waitFor(() => expect(screen.getByText('ModeToggle')).toBeTruthy());
    expect(fixture.nativeElement.querySelector('[data-scroll-anchor="true"]')).toBeTruthy();
    expect(fixture.componentInstance.revision()).toBeGreaterThan(0);
  });

  it('prefills the prompt on edit and emits edit with the revised text', async () => {
    const edit = vi.fn();
    const send = vi.fn();
    const { fixture } = await render(AiChatComponent, {
      providers: [...provideMarkdown()],
      inputs: { messages },
      on: { edit, send },
    });
    fireEvent.click(screen.getByLabelText('Edit'));
    expect(fixture.componentInstance.editingMessageId()).toBe('u1');
    expect(fixture.componentInstance.draft()).toBe('Add dark mode');
    await fixture.whenStable();
    const input = screen.getByLabelText('Message') as HTMLTextAreaElement;
    expect(input.value).toBe('Add dark mode');
    input.value = 'Add light mode';
    fireEvent.input(input);
    fireEvent.keyDown(input, { key: 'Enter' });
    expect(edit).toHaveBeenCalledWith({ id: 'u1', text: 'Add light mode' });
    expect(send).not.toHaveBeenCalled();
  });

  it('does not render a reset button', async () => {
    await render(AiChatComponent, {
      providers: [...provideMarkdown()],
      inputs: { messages, status: 'streaming' },
    });
    expect(screen.queryByLabelText('Reset conversation')).toBeNull();
  });
});
