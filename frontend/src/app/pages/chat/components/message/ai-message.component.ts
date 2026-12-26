import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  computed,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ButtonModule } from '@openng/optimus-ui/button';
import { TooltipModule } from '@openng/optimus-ui/tooltip';
import { timer } from 'rxjs';
import { AiBubbleComponent } from '../shared/ai-bubble.component';
import { AiMarkdownComponent } from '../shared/ai-markdown.component';
import { messageText } from '../shared/ai-format';
import type { AiFeedback, AiMessage, AiPart, AiSource } from '../shared/ai-types';
import { AiReasoningComponent } from '../reasoning/ai-reasoning.component';
import { AiToolComponent } from '../tool/ai-tool.component';
import { AiConfirmationComponent } from '../confirmation/ai-confirmation.component';
import { AiSubagentComponent } from '../subagent/ai-subagent.component';
import { AiPlanComponent } from '../plan/ai-plan.component';
import { AiTaskComponent } from '../task/ai-task.component';
import { AiQueueComponent } from '../queue/ai-queue.component';
import { AiCheckpointComponent } from '../checkpoint/ai-checkpoint.component';
import { AiSourcesComponent } from '../sources/ai-sources.component';
import { AiTerminalComponent } from '../terminal/ai-terminal.component';

/** One user or assistant turn, with part rendering and message actions. */
@Component({
  selector: 'app-ai-message',
  standalone: true,
  imports: [
    ButtonModule,
    TooltipModule,
    AiBubbleComponent,
    AiMarkdownComponent,
    AiReasoningComponent,
    AiToolComponent,
    AiConfirmationComponent,
    AiSubagentComponent,
    AiPlanComponent,
    AiTaskComponent,
    AiQueueComponent,
    AiCheckpointComponent,
    AiSourcesComponent,
    AiTerminalComponent,
  ],
  templateUrl: './ai-message.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: {
    '[attr.data-role]': 'message().role',
    '[attr.aria-busy]': 'streaming()',
    class: 'block w-full',
  },
})
export class AiMessageComponent {
  readonly message = input.required<AiMessage>();
  readonly streaming = input(false);
  readonly showActions = input(true);

  readonly copy = output<string>();
  readonly feedback = output<AiFeedback>();
  readonly retry = output<void>();
  readonly edit = output<void>();
  readonly checkpointRestore = output<string>();
  readonly approveTool = output<string>();
  readonly denyTool = output<string>();

  readonly copied = signal(false);
  readonly selectedFeedback = signal<AiFeedback>(null);
  readonly text = computed(() => messageText(this.message()));
  readonly sources = computed<AiSource[]>(
    () =>
      this.message()
        .parts.filter((part): part is Extract<AiPart, { type: 'source' }> => part.type === 'source')
        .map((part) => ({ url: part.url, title: part.title, description: part.description })),
  );
  private readonly destroyRef = inject(DestroyRef);

  copyMessage(): void {
    const value = this.text();
    if (typeof navigator === 'undefined' || !navigator.clipboard?.writeText) {
      return;
    }
    navigator.clipboard.writeText(value).then(() => {
      this.copied.set(true);
      this.copy.emit(value);
      timer(2000)
        .pipe(takeUntilDestroyed(this.destroyRef))
        .subscribe(() => this.copied.set(false));
    });
  }

  toggleFeedback(value: Exclude<AiFeedback, null>): void {
    const next = this.selectedFeedback() === value ? null : value;
    this.selectedFeedback.set(next);
    this.feedback.emit(next);
  }
}
