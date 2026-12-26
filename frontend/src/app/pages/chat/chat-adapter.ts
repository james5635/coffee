import type { ChatStatus, UIMessage } from 'ai/ui';
import type { AiChatStatus } from './components/chat/ai-chat.component';
import type {
  AiMessage,
  AiPart,
  AiToolInput,
  AiToolPart,
  AiToolState,
} from './components/shared/ai-types';

/** Maps AI SDK chat status onto the presentational chat component status. */
export function toAiChatStatus(status: ChatStatus): AiChatStatus {
  switch (status) {
    case 'submitted':
      return 'submitted';
    case 'streaming':
      return 'streaming';
    case 'error':
      return 'error';
    default:
      return 'idle';
  }
}

/** Converts a generic tool input object to the presentational tool input shape. */
function toToolInput(input: unknown): AiToolInput | undefined {
  if (typeof input !== 'object' || input === null || Array.isArray(input)) {
    return undefined;
  }
  return input as AiToolInput;
}

/** Stringifies a tool result for the presentational code/trace view. */
function toOutputText(value: unknown): string | undefined {
  if (value === undefined) {
    return undefined;
  }
  return typeof value === 'string' ? value : JSON.stringify(value, null, 2);
}

/** Converts a dynamic or static tool call part to the presentational model. */
function toToolPart(part: UIMessage['parts'][number]): AiPart | null {
  const record = part as Record<string, unknown>;
  const type = record['type'];
  if (typeof type !== 'string' || !type.startsWith('tool-')) {
    return null;
  }
  const name = type === 'dynamic-tool' ? String(record['toolName'] ?? 'tool') : type.slice(5);
  const state = record['state'];
  const validStates: AiToolState[] = [
    'input-streaming',
    'input-available',
    'approval-requested',
    'approval-responded',
    'output-available',
    'output-error',
    'output-denied',
  ];
  if (typeof state !== 'string' || !validStates.includes(state as AiToolState)) {
    return null;
  }
  const approval = record['approval'] as { approved?: boolean } | undefined;
  const tool: AiToolPart = {
    id: String(record['toolCallId'] ?? ''),
    name,
    label: typeof record['title'] === 'string' ? record['title'] : name,
    state: state as AiToolState,
  };
  const input = toToolInput(record['input']);
  if (input) {
    tool.input = input;
  }
  const outputText = toOutputText(record['output']);
  if (outputText !== undefined) {
    tool.outputText = outputText;
  }
  if (typeof record['errorText'] === 'string') {
    tool.errorText = record['errorText'];
  }
  if (approval?.approved !== undefined) {
    tool.approved = approval.approved;
  }
  return { type: 'tool', tool };
}

/** Converts one AI SDK UI message part to a presentational part, or null if unsupported. */
function toAiPart(part: UIMessage['parts'][number]): AiPart | null {
  switch (part.type) {
    case 'text':
      return { type: 'text', text: part.text };
    case 'reasoning':
      return part.state === 'streaming'
        ? { type: 'reasoning', text: part.text, running: true }
        : { type: 'reasoning', text: part.text };
    case 'source-url':
      return { type: 'source', url: part.url, title: part.title };
    case 'file':
      return {
        type: 'text',
        text: `[Attachment: ${part.filename ?? part.mediaType}]`,
      };
    case 'step-start':
      return null;
    default:
      return toToolPart(part);
  }
}

/** Converts AI SDK UI messages into the presentational `AiMessage[]` model. */
export function toAiMessages(messages: UIMessage[]): AiMessage[] {
  return messages.map((message) => ({
    id: message.id,
    role: message.role,
    parts: message.parts
      .map((part) => toAiPart(part))
      .filter((part): part is AiPart => part !== null),
  }));
}
