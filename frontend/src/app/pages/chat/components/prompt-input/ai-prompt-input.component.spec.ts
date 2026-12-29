import { fireEvent, render, screen } from '@testing-library/angular';
import { describe, expect, it, vi } from 'vitest';
import { AiPromptInputComponent } from './ai-prompt-input.component';

describe('AiPromptInputComponent', () => {
  it('sends text on Enter and clears the field', async () => {
    const send = vi.fn();
    const { fixture } = await render(AiPromptInputComponent, { on: { send } });
    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = 'Add dark mode';
    fireEvent.input(textarea);
    fireEvent.keyDown(textarea, { key: 'Enter' });
    expect(send).toHaveBeenCalledWith({ text: 'Add dark mode', attachments: [] });
    expect(fixture.componentInstance.value()).toBe('');
  });

  it('keeps the draft on Shift+Enter', async () => {
    const send = vi.fn();
    await render(AiPromptInputComponent, { on: { send } });
    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = 'First line';
    fireEvent.input(textarea);
    fireEvent.keyDown(textarea, { key: 'Enter', shiftKey: true });
    expect(send).not.toHaveBeenCalled();
  });

  it('disables send until there is text and submits from the send button', async () => {
    const send = vi.fn();
    await render(AiPromptInputComponent, { on: { send } });
    const button = screen.getByLabelText('Send') as HTMLButtonElement;
    expect(button.disabled).toBe(true);

    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = '  Check stock  ';
    fireEvent.input(textarea);
    expect(button.disabled).toBe(false);

    fireEvent.click(button);
    expect(send).toHaveBeenCalledWith({ text: 'Check stock', attachments: [] });
  });

  it('does not send while streaming and emits stop instead', async () => {
    const send = vi.fn();
    const stop = vi.fn();
    await render(AiPromptInputComponent, {
      inputs: { streaming: true, value: 'Pending' },
      on: { send, stop },
    });
    fireEvent.click(screen.getByLabelText('Stop generating'));
    expect(stop).toHaveBeenCalledTimes(1);
    expect(send).not.toHaveBeenCalled();
  });

  it('removes an attachment chip', async () => {
    const { fixture } = await render(AiPromptInputComponent, {
      inputs: { attachments: [{ id: 'a1', name: 'notes.txt' }] },
    });
    expect(screen.getByText('notes.txt')).toBeTruthy();
    fireEvent.click(screen.getByLabelText('Remove notes.txt'));
    expect(fixture.componentInstance.attachments()).toEqual([]);
  });
});
