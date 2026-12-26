import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  inject,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ButtonModule } from '@openng/optimus-ui/button';
import { timer } from 'rxjs';
import { AiChatComponent, type AiChatStatus } from './components/chat/ai-chat.component';
import type { AiMessage, AiPart } from './components/shared/ai-types';
import type { AiPromptSubmit } from './components/prompt-input/ai-prompt-input.component';
import { AiMessageDemoComponent } from './components/message/ai-message.demo';
import { AiPromptInputDemoComponent } from './components/prompt-input/ai-prompt-input.demo';
import { AiSuggestionDemoComponent } from './components/suggestion/ai-suggestion.demo';
import { AiCheckpointDemoComponent } from './components/checkpoint/ai-checkpoint.demo';
import { AiModelSelectorDemoComponent } from './components/model-selector/ai-model-selector.demo';
import { AiContextDemoComponent } from './components/context/ai-context.demo';
import { AiReasoningDemoComponent } from './components/reasoning/ai-reasoning.demo';
import { AiChainOfThoughtDemoComponent } from './components/chain-of-thought/ai-chain-of-thought.demo';
import { AiPlanDemoComponent } from './components/plan/ai-plan.demo';
import { AiTaskDemoComponent } from './components/task/ai-task.demo';
import { AiQueueDemoComponent } from './components/queue/ai-queue.demo';
import { AiSubagentDemoComponent } from './components/subagent/ai-subagent.demo';
import { AiToolDemoComponent } from './components/tool/ai-tool.demo';
import { AiConfirmationDemoComponent } from './components/confirmation/ai-confirmation.demo';
import { AiTerminalDemoComponent } from './components/terminal/ai-terminal.demo';
import { AiTestResultsDemoComponent } from './components/test-results/ai-test-results.demo';
import { AiStackTraceDemoComponent } from './components/stack-trace/ai-stack-trace.demo';
import { AiFileTreeDemoComponent } from './components/file-tree/ai-file-tree.demo';
import { AiSourcesDemoComponent } from './components/sources/ai-sources.demo';
import { AiInlineCitationDemoComponent } from './components/inline-citation/ai-inline-citation.demo';

const SCRIPTED_TURNS: AiPart[][] = [
  [
    { type: 'reasoning', text: 'Check how the theme is configured before changing anything.', running: true },
  ],
  [
    { type: 'reasoning', text: 'Check how the theme is configured before changing anything.', duration: '2s' },
    {
      type: 'tool',
      tool: {
        id: 't1', name: 'runCommand', label: 'runCommand', state: 'input-available',
        input: { command: 'rg -l ThemeProvider app' },
      },
    },
  ],
  [
    { type: 'reasoning', text: 'Check how the theme is configured before changing anything.', duration: '2s' },
    {
      type: 'tool',
      tool: {
        id: 't1', name: 'runCommand', label: 'runCommand', state: 'output-available',
        input: { command: 'rg -l ThemeProvider app' }, output: { stdout: 'app/layout.tsx' },
      },
    },
    { type: 'text', text: 'next-themes is already configured in `app/layout.tsx`.' },
  ],
  [
    { type: 'reasoning', text: 'Check how the theme is configured before changing anything.', duration: '2s' },
    {
      type: 'tool',
      tool: {
        id: 't1', name: 'runCommand', label: 'runCommand', state: 'output-available',
        input: { command: 'rg -l ThemeProvider app' }, output: { stdout: 'app/layout.tsx' },
      },
    },
    {
      type: 'text',
      text: 'next-themes is already configured in `app/layout.tsx`, so the toggle only has to call `setTheme`.\n\n- Added `mode-toggle.tsx` with Light and Dark options.\n- Placed it next to the Appearance heading.',
    },
    { type: 'source', url: 'https://nextjs.org/docs', title: 'App Router docs' },
  ],
];

/** Mock streaming agent conversation plus a gallery of every pattern state. */
@Component({
  selector: 'app-chat-demo',
  standalone: true,
  imports: [
    ButtonModule,
    AiChatComponent,
    AiMessageDemoComponent,
    AiPromptInputDemoComponent,
    AiSuggestionDemoComponent,
    AiCheckpointDemoComponent,
    AiModelSelectorDemoComponent,
    AiContextDemoComponent,
    AiReasoningDemoComponent,
    AiChainOfThoughtDemoComponent,
    AiPlanDemoComponent,
    AiTaskDemoComponent,
    AiQueueDemoComponent,
    AiSubagentDemoComponent,
    AiToolDemoComponent,
    AiConfirmationDemoComponent,
    AiTerminalDemoComponent,
    AiTestResultsDemoComponent,
    AiStackTraceDemoComponent,
    AiFileTreeDemoComponent,
    AiSourcesDemoComponent,
    AiInlineCitationDemoComponent,
  ],
  templateUrl: './chat-demo.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ChatDemoComponent {
  readonly view = signal<'conversation' | 'gallery'>('conversation');
  readonly status = signal<AiChatStatus>('idle');
  readonly messages = signal<AiMessage[]>([]);
  readonly usage = { input: 8420, output: 1260, reasoning: 980, limit: 128000 };
  readonly suggestions = ['Add a dark mode toggle', 'Fix the failing build', 'Write tests for the form'];
  private readonly destroyRef = inject(DestroyRef);

  onSend(payload: AiPromptSubmit): void {
    const id = `u-${Date.now()}`;
    this.messages.update((current) => [
      ...current,
      { id, role: 'user', parts: [{ type: 'text', text: payload.text }] },
      { id: `a-${id}`, role: 'assistant', parts: [] },
    ]);
    this.status.set('streaming');
    SCRIPTED_TURNS.forEach((parts, index) => {
      timer(180 * (index + 1))
        .pipe(takeUntilDestroyed(this.destroyRef))
        .subscribe(() => this.applyStep(`a-${id}`, parts));
    });
    timer(180 * SCRIPTED_TURNS.length + 100)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe(() => this.status.set('idle'));
  }

  onStop(): void {
    this.status.set('idle');
  }

  onReset(): void {
    this.messages.set([]);
    this.status.set('idle');
  }

  onEdit(payload: { id: string; text: string }): void {
    this.onSend({ text: payload.text, attachments: [] });
  }

  private applyStep(id: string, parts: AiPart[]): void {
    this.messages.update((current) =>
      current.map((message) =>
        message.id === id ? { ...message, parts } : message,
      ),
    );
  }
}
