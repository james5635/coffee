import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { ChatDemoComponent } from './chat-demo.component';

describe('ChatDemoComponent', () => {
  it('streams a scripted agent reply after sending a prompt', async () => {
    await render(ChatDemoComponent);
    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = 'Add a dark mode toggle';
    fireEvent.input(textarea);
    fireEvent.keyDown(textarea, { key: 'Enter' });
    await waitFor(
      () => expect(screen.getByText('Check how the theme is configured before changing anything.')).toBeTruthy(),
      { timeout: 3000 },
    );
    await waitFor(() => expect(screen.getByText('mode-toggle.tsx')).toBeTruthy(), {
      timeout: 3000,
    });
  }, 15000);

  it('switches to the pattern gallery', async () => {
    await render(ChatDemoComponent);
    fireEvent.click(screen.getByText('Pattern gallery'));
    expect(screen.getByText('Chain of Thought')).toBeTruthy();
    expect(screen.getByText('Inline Citation')).toBeTruthy();
  }, 15000);
});
