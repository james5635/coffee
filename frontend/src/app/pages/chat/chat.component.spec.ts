import { fireEvent, render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { ChatComponent } from './chat.component';

describe('ChatComponent', () => {
  it('renders the chat shell and appends sent user messages', async () => {
    await render(ChatComponent);
    expect(screen.getByLabelText('Message')).toBeTruthy();
    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = 'Hello';
    fireEvent.input(textarea);
    fireEvent.keyDown(textarea, { key: 'Enter' });
    expect(screen.getByText('Hello')).toBeTruthy();
  });
});
