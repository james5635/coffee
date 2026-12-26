import type { UIMessage } from 'ai';
import { describe, expect, it } from 'vitest';
import { toAiChatStatus, toAiMessages } from './chat-adapter';

describe('chat adapter', () => {
  it('maps text parts and preserves message order', () => {
    const messages: UIMessage[] = [
      { id: 'u1', role: 'user', parts: [{ type: 'text', text: 'What is open?' }] },
      { id: 'a1', role: 'assistant', parts: [{ type: 'text', text: 'The counter opens at dawn.' }] },
    ];
    const result = toAiMessages(messages);
    expect(result).toEqual([
      { id: 'u1', role: 'user', parts: [{ type: 'text', text: 'What is open?' }] },
      { id: 'a1', role: 'assistant', parts: [{ type: 'text', text: 'The counter opens at dawn.' }] },
    ]);
  });

  it('maps reasoning, source and tool parts to presentational parts', () => {
    const messages: UIMessage[] = [
      {
        id: 'a1',
        role: 'assistant',
        parts: [
          { type: 'reasoning', text: 'Checking the menu' },
          { type: 'source-url', sourceId: 's1', url: 'https://coffee.local/menu', title: 'Menu' },
          { type: 'step-start' },
          {
            type: 'tool-menu',
            toolCallId: 'call-1',
            state: 'output-available',
            input: { query: 'espresso' },
            output: { items: ['espresso'] },
          },
          { type: 'text', text: 'We have espresso.' },
        ],
      },
    ];
    const result = toAiMessages(messages);
    expect(result[0].parts).toEqual([
      { type: 'reasoning', text: 'Checking the menu' },
      { type: 'source', url: 'https://coffee.local/menu', title: 'Menu' },
      {
        type: 'tool',
        tool: {
          id: 'call-1',
          name: 'menu',
          label: 'menu',
          state: 'output-available',
          input: { query: 'espresso' },
          outputText: '{\n  "items": [\n    "espresso"\n  ]\n}',
        },
      },
      { type: 'text', text: 'We have espresso.' },
    ]);
  });

  it('renders file attachments as text and ignores unknown parts', () => {
    const messages: UIMessage[] = [
      {
        id: 'u1',
        role: 'user',
        parts: [
          { type: 'file', url: 'data:text/plain;base64,SGk=', mediaType: 'text/plain', filename: 'note.txt' },
          { type: 'custom-unknown', data: {} } as never,
        ],
      },
    ];
    expect(toAiMessages(messages)[0].parts).toEqual([
      { type: 'text', text: '[Attachment: note.txt]' },
    ]);
  });

  it('maps chat status to the presentational status union', () => {
    expect(toAiChatStatus('ready')).toBe('idle');
    expect(toAiChatStatus('submitted')).toBe('submitted');
    expect(toAiChatStatus('streaming')).toBe('streaming');
    expect(toAiChatStatus('error')).toBe('error');
  });
});
