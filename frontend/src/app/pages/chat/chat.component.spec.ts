import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { MessageService } from '@openng/optimus-ui/api';
import { AuthStateService } from '../../services/auth-state.service';
import { ChatComponent } from './chat.component';

function sseResponse(chunks: object[]): Response {
  const body = `${chunks.map((chunk) => `data: ${JSON.stringify(chunk)}\n\n`).join('')}data: [DONE]\n\n`;
  return new Response(body, {
    status: 200,
    headers: {
      'content-type': 'text/event-stream',
      'x-vercel-ai-ui-message-stream': 'v1',
    },
  });
}

function assistantStream(text: string): Response {
  return sseResponse([
    { type: 'start', messageId: 'a1' },
    { type: 'text-start', id: 't1' },
    { type: 'text-delta', id: 't1', delta: text },
    { type: 'text-end', id: 't1' },
    { type: 'finish' },
  ]);
}

const messageServiceAdd = vi.fn();

async function setup() {
  return render(ChatComponent, {
    providers: [
      { provide: AuthStateService, useValue: { accessToken: () => 'test-access-token' } },
      { provide: MessageService, useValue: { add: messageServiceAdd } },
    ],
  });
}

describe('ChatComponent', () => {
  const fetchMock = vi.fn();

  afterEach(() => {
    fetchMock.mockReset();
    messageServiceAdd.mockReset();
    vi.unstubAllGlobals();
  });

  it('bounds the chat surface so the outer content pane never scrolls', async () => {
    fetchMock.mockResolvedValue(assistantStream('Ready.'));
    vi.stubGlobal('fetch', fetchMock);
    const { fixture } = await setup();
    const root = fixture.nativeElement.firstElementChild as HTMLElement;
    const container = root.firstElementChild as HTMLElement;
    const card = container.firstElementChild as HTMLElement;
    expect(root.classList.contains('h-full')).toBe(true);
    expect(root.classList.contains('overflow-hidden')).toBe(true);
    expect(root.classList.contains('p-4')).toBe(true);
    expect(root.classList.contains('md:p-8')).toBe(true);
    expect(container.classList.contains('max-w-5xl')).toBe(true);
    expect(card.classList.contains('min-h-0')).toBe(true);
    expect(card.classList.contains('overflow-hidden')).toBe(true);
    expect(card.classList.contains('bg-surface-0')).toBe(false);
    expect(card.classList.contains('dark:bg-surface-900')).toBe(false);

    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = 'Hello';
    fireEvent.input(textarea);
    fireEvent.keyDown(textarea, { key: 'Enter' });
    await waitFor(() => expect(screen.getByText('Ready.')).toBeTruthy());
    expect(
      screen.getByRole('log', { name: 'Conversation' }).classList.contains('overflow-y-auto'),
    ).toBe(true);
  });

  it('sends the bearer token and renders the streamed assistant response', async () => {
    fetchMock.mockResolvedValue(assistantStream('Fresh espresso is ready.'));
    vi.stubGlobal('fetch', fetchMock);
    await setup();

    expect(screen.queryByText('Counter Assistant')).toBeNull();
    expect(screen.queryByText('Ask about shop operations, menu and staff workflow.')).toBeNull();
    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = 'What is fresh?';
    fireEvent.input(textarea);
    fireEvent.keyDown(textarea, { key: 'Enter' });

    await waitFor(() => expect(screen.getByText('Fresh espresso is ready.')).toBeTruthy());
    expect(screen.getByText('What is fresh?')).toBeTruthy();
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/chat');
    expect(new Headers(init.headers as HeadersInit).get('Authorization')).toBe(
      'Bearer test-access-token',
    );
    const body = JSON.parse(init.body as string);
    expect(body.messages).toEqual([
      expect.objectContaining({
        role: 'user',
        parts: [{ type: 'text', text: 'What is fresh?' }],
      }),
    ]);
  });

  it('shows request errors as a toast', async () => {
    fetchMock.mockResolvedValue(
      new Response('Authentication required', {
        status: 401,
        headers: { 'content-type': 'text/plain' },
      }),
    );
    vi.stubGlobal('fetch', fetchMock);
    await setup();

    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = 'Hello';
    fireEvent.input(textarea);
    fireEvent.keyDown(textarea, { key: 'Enter' });

    await waitFor(() => expect(messageServiceAdd).toHaveBeenCalledTimes(1));
    expect(messageServiceAdd).toHaveBeenCalledWith({
      detail: 'Authentication required',
      severity: 'error',
    });
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('clears the conversation on reset', async () => {
    fetchMock.mockResolvedValue(assistantStream('Ready.'));
    vi.stubGlobal('fetch', fetchMock);
    await setup();

    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = 'Are you ready?';
    fireEvent.input(textarea);
    fireEvent.keyDown(textarea, { key: 'Enter' });
    await waitFor(() => expect(screen.getByText('Ready.')).toBeTruthy());

    fireEvent.click(screen.getByRole('button', { name: 'Reset conversation' }));
    await waitFor(() => expect(screen.queryByText('Ready.')).toBeNull());
    expect(screen.queryByText('Are you ready?')).toBeNull();
  });

  it('regenerates the last assistant response on retry', async () => {
    fetchMock
      .mockResolvedValueOnce(assistantStream('First answer.'))
      .mockResolvedValueOnce(assistantStream('Second answer.'));
    vi.stubGlobal('fetch', fetchMock);
    await setup();

    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = 'Question';
    fireEvent.input(textarea);
    fireEvent.keyDown(textarea, { key: 'Enter' });
    await waitFor(() => expect(screen.getByText('First answer.')).toBeTruthy());

    fireEvent.click(screen.getByRole('button', { name: 'Retry' }));
    await waitFor(() => expect(screen.getByText('Second answer.')).toBeTruthy());
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it('resends an edited user message', async () => {
    fetchMock
      .mockResolvedValueOnce(assistantStream('Original answer.'))
      .mockResolvedValueOnce(assistantStream('Edited answer.'));
    vi.stubGlobal('fetch', fetchMock);
    await setup();

    const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
    textarea.value = 'Original question';
    fireEvent.input(textarea);
    fireEvent.keyDown(textarea, { key: 'Enter' });
    await waitFor(() => expect(screen.getByText('Original answer.')).toBeTruthy());

    fireEvent.click(screen.getByRole('button', { name: 'Edit' }));
    const editor = screen.getByLabelText('Message') as HTMLTextAreaElement;
    editor.value = 'Edited question';
    fireEvent.input(editor);
    fireEvent.keyDown(editor, { key: 'Enter' });
    await waitFor(() => expect(screen.getByText('Edited answer.')).toBeTruthy());
    const lastBody = JSON.parse(fetchMock.mock.calls[1][1].body as string);
    expect(lastBody.messages[0].parts[0].text).toBe('Edited question');
  });
});
