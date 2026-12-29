import { fireEvent, render, screen, waitFor } from '@testing-library/angular';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { MessageService } from '@openng/optimus-ui/api';
import { provideMarkdown } from 'ngx-markdown';
import { AuthStateService } from '../../services/auth-state.service';
import { ChatHistoryService, type ChatSummary } from '../../services/chat-history.service';
import { ChatComponent, deriveChatTitle } from './chat.component';
import { stubChatMarkdownGlobals } from './components/shared/chat-markdown.testing';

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

let streamCounter = 0;

function assistantStream(text: string): Response {
  const messageId = `a${++streamCounter}`;
  const textId = `t${streamCounter}`;
  return sseResponse([
    { type: 'start', messageId },
    { type: 'text-start', id: textId },
    { type: 'text-delta', id: textId, delta: text },
    { type: 'text-end', id: textId },
    { type: 'finish' },
  ]);
}

const messageServiceAdd = vi.fn();
const historyService = {
  list: vi.fn(),
  get: vi.fn(),
  create: vi.fn(),
  append: vi.fn(),
  rename: vi.fn(),
  delete: vi.fn(),
};

const savedChat: ChatSummary = {
  id: 'chat-1',
  title: 'Morning shift',
  createdAt: '2026-12-28T09:00:00Z',
  updatedAt: '2026-12-28T09:05:00Z',
};

async function setup() {
  return render(ChatComponent, {
    providers: [
      ...provideMarkdown(),
      { provide: AuthStateService, useValue: { accessToken: () => 'test-access-token' } },
      { provide: MessageService, useValue: { add: messageServiceAdd } },
      { provide: ChatHistoryService, useValue: historyService },
    ],
  });
}

function submitMessage(text: string): void {
  const textarea = screen.getByLabelText('Message') as HTMLTextAreaElement;
  textarea.value = text;
  fireEvent.input(textarea);
  fireEvent.keyDown(textarea, { key: 'Enter' });
}

describe('ChatComponent', () => {
  beforeEach(stubChatMarkdownGlobals);
  const fetchMock = vi.fn();

  afterEach(() => {
    fetchMock.mockReset();
    messageServiceAdd.mockReset();
    for (const mock of Object.values(historyService)) {
      mock.mockReset();
    }
    vi.unstubAllGlobals();
  });

  it('bounds the chat surface so the outer content pane never scrolls', async () => {
    fetchMock.mockResolvedValue(assistantStream('Ready.'));
    vi.stubGlobal('fetch', fetchMock);
    const { fixture } = await setup();
    const root = fixture.nativeElement.firstElementChild as HTMLElement;
    const header = root.querySelector('header') as HTMLElement;
    const content = root.querySelector('app-ai-chat')?.parentElement as HTMLElement;
    expect(root.classList.contains('h-full')).toBe(true);
    expect(root.classList.contains('overflow-hidden')).toBe(true);
    expect(header.classList.contains('shrink-0')).toBe(true);
    expect(content.classList.contains('min-h-0')).toBe(true);
    expect(content.classList.contains('flex-1')).toBe(true);

    submitMessage('Hello');
    await waitFor(() => expect(screen.getByText('Ready.')).toBeTruthy());
    expect(
      screen.getByRole('log', { name: 'Conversation' }).classList.contains('chat-scrollbar'),
    ).toBe(true);
    expect(
      screen.getByRole('log', { name: 'Conversation' }).classList.contains('overflow-y-auto'),
    ).toBe(true);
  });

  it('sends the bearer token and renders the streamed assistant response', async () => {
    fetchMock.mockResolvedValue(assistantStream('Fresh espresso is ready.'));
    vi.stubGlobal('fetch', fetchMock);
    const { fixture } = await setup();

    expect(screen.queryByText('Counter Assistant')).toBeNull();
    expect(screen.queryByText('Ask about shop operations, menu and staff workflow.')).toBeNull();
    expect(fixture.nativeElement.querySelector('app-ai-suggestion')).toBeNull();
    submitMessage('What is fresh?');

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

    submitMessage('Hello');

    await waitFor(() => expect(messageServiceAdd).toHaveBeenCalledTimes(1));
    expect(messageServiceAdd).toHaveBeenCalledWith({
      detail: 'Authentication required',
      severity: 'error',
    });
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('regenerates the last assistant response on retry', async () => {
    fetchMock
      .mockResolvedValueOnce(assistantStream('First answer.'))
      .mockResolvedValueOnce(assistantStream('Second answer.'));
    vi.stubGlobal('fetch', fetchMock);
    await setup();

    submitMessage('Question');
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

    submitMessage('Original question');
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

  it('shows the chat title on the left and a search button on the right of the header', async () => {
    const { fixture } = await setup();
    const header = fixture.nativeElement.querySelector('header') as HTMLElement;
    expect(header.querySelector('h1')?.textContent).toContain('New chat');
    const buttons = Array.from(header.querySelectorAll('button'));
    expect(buttons.at(-1)?.getAttribute('aria-label')).toBe('Search chat history');
  });

  it('lists saved chats in a dialog when search is clicked and loads the selected chat', async () => {
    historyService.list.mockResolvedValue([savedChat]);
    historyService.get.mockResolvedValue({
      ...savedChat,
      messages: [
        { id: 'm1', role: 'user', parts: [{ type: 'text', text: 'Shift notes' }], createdAt: '' },
        {
          id: 'm2',
          role: 'assistant',
          parts: [{ type: 'text', text: 'Notes saved.' }],
          createdAt: '',
        },
      ],
    });
    await setup();

    fireEvent.click(screen.getByRole('button', { name: 'Search chat history' }));
    expect(await screen.findByText('Morning shift')).toBeTruthy();
    expect(historyService.list).toHaveBeenCalledTimes(1);

    fireEvent.click(screen.getByRole('button', { name: /Morning shift/ }));
    await waitFor(() => expect(screen.getByText('Notes saved.')).toBeTruthy());
    expect(screen.getByRole('heading', { name: 'Morning shift' })).toBeTruthy();
    expect(historyService.get).toHaveBeenCalledWith('chat-1');
  });

  it('filters chat history by title', async () => {
    historyService.list.mockResolvedValue([
      savedChat,
      { ...savedChat, id: 'chat-2', title: 'Espresso pricing' },
    ]);
    await setup();

    fireEvent.click(screen.getByRole('button', { name: 'Search chat history' }));
    await screen.findByText('Espresso pricing');
    const filter = screen.getByLabelText('Search chats') as HTMLInputElement;
    filter.value = 'espresso';
    fireEvent.input(filter);
    expect(screen.queryByText('Morning shift')).toBeNull();
    expect(screen.getByText('Espresso pricing')).toBeTruthy();
  });

  it('saves a new chat automatically after a response and appends only new messages afterwards', async () => {
    fetchMock
      .mockResolvedValueOnce(assistantStream('First answer.'))
      .mockResolvedValueOnce(assistantStream('Second answer.'));
    historyService.create.mockResolvedValue(savedChat);
    historyService.append.mockResolvedValue(savedChat);
    vi.stubGlobal('fetch', fetchMock);
    await setup();

    submitMessage('What is fresh?');
    await waitFor(() => expect(screen.getByText('First answer.')).toBeTruthy());
    await waitFor(() => expect(historyService.create).toHaveBeenCalledWith('What is fresh?'));
    await waitFor(() => expect(historyService.append).toHaveBeenCalledTimes(1));
    expect(historyService.append.mock.calls[0][0]).toBe('chat-1');
    expect(historyService.append.mock.calls[0][1]).toHaveLength(2);
    expect(screen.getByRole('heading', { name: 'Morning shift' })).toBeTruthy();

    submitMessage('And the price?');
    await waitFor(() => expect(screen.getByText('Second answer.')).toBeTruthy());
    await waitFor(() => expect(historyService.append).toHaveBeenCalledTimes(2));
    expect(historyService.append.mock.calls[1][1]).toHaveLength(2);
    expect(historyService.create).toHaveBeenCalledTimes(1);
  });

  it('derives a title from the first user text message', () => {
    expect(
      deriveChatTitle([
        {
          id: 'u1',
          role: 'user',
          parts: [{ type: 'text', text: '  How\n are  refunds  recorded? ' }],
        },
      ]),
    ).toBe('How are refunds recorded?');
    expect(deriveChatTitle([])).toBe('New chat');
  });
});
