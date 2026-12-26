import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  input,
  output,
  signal,
} from '@angular/core';
import { ButtonModule } from '@openng/optimus-ui/button';
import { AiMessageComponent } from '../message/ai-message.component';
import { AiPromptInputComponent, type AiPromptSubmit } from '../prompt-input/ai-prompt-input.component';
import { AiSuggestionComponent } from '../suggestion/ai-suggestion.component';
import { AiContextComponent } from '../context/ai-context.component';
import { AiScrollContainerComponent } from '../shared/ai-scroll-container.component';
import { messageText } from '../shared/ai-format';
import type { AiEffort, AiFeedback, AiMessage, AiOption, AiUsage } from '../shared/ai-types';

export type AiChatStatus = 'idle' | 'submitted' | 'streaming' | 'error';

/** Conversation thread with user-turn scroll anchors and a prompt field. */
@Component({
  selector: 'app-ai-chat',
  standalone: true,
  imports: [
    ButtonModule,
    AiMessageComponent,
    AiPromptInputComponent,
    AiSuggestionComponent,
    AiContextComponent,
    AiScrollContainerComponent,
  ],
  templateUrl: './ai-chat.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'flex h-full min-h-0 w-full flex-col' },
})
export class AiChatComponent {
  readonly messages = input.required<AiMessage[]>();
  readonly status = input<AiChatStatus>('idle');
  readonly suggestions = input<string[]>([]);
  readonly models = input<AiOption[]>([]);
  readonly efforts = input<AiEffort[]>([]);
  readonly usage = input<AiUsage | undefined>(undefined);
  readonly title = input('New Thread');
  readonly subtitle = input('Ask the agent to change your code.');
  readonly emptyDescription = input('The agent can read your code, run commands and make changes.');

  readonly copy = output<string>();
  readonly send = output<AiPromptSubmit>();
  readonly stop = output<void>();
  readonly reset = output<void>();
  readonly retry = output<string>();
  readonly edit = output<{ id: string; text: string }>();
  readonly feedback = output<{ id: string; feedback: AiFeedback }>();
  readonly approveTool = output<string>();
  readonly denyTool = output<string>();
  readonly checkpointRestore = output<string>();
  readonly selectSuggestion = output<string>();

  readonly busy = computed(() => this.status() === 'submitted' || this.status() === 'streaming');
  readonly revision = signal(0);
  readonly draft = signal('');
  readonly editingMessageId = signal<string | null>(null);
  private readonly contentKey = computed(() => {
    const messages = this.messages();
    const last = messages.at(-1);
    return `${messages.length}:${last?.parts.length ?? 0}:${last ? messageText(last).length : 0}`;
  });

  constructor() {
    effect(() => {
      this.contentKey();
      this.revision.update((value) => value + 1);
    });
  }

  onEdit(id: string): void {
    const message = this.messages().find((item) => item.id === id);
    this.editingMessageId.set(message ? id : null);
    this.draft.set(message ? messageText(message) : '');
  }

  onSend(payload: AiPromptSubmit): void {
    const editingId = this.editingMessageId();
    if (editingId !== null) {
      this.editingMessageId.set(null);
      this.edit.emit({ id: editingId, text: payload.text });
      return;
    }
    this.send.emit(payload);
  }

  onReset(): void {
    this.editingMessageId.set(null);
    this.draft.set('');
    this.reset.emit();
  }

  onSelectSuggestion(prompt: string): void {
    this.editingMessageId.set(null);
    this.selectSuggestion.emit(prompt);
    this.send.emit({ text: prompt, attachments: [] });
  }
}
