import { ChangeDetectionStrategy, Component, computed, input, model, output } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ButtonModule } from '@openng/optimus-ui/button';
import { ChipModule } from '@openng/optimus-ui/chip';
import { InputGroupModule } from '@openng/optimus-ui/inputgroup';
import { InputGroupAddonModule } from '@openng/optimus-ui/inputgroupaddon';
import { TextareaModule } from '@openng/optimus-ui/textarea';
import { AiModelSelectorComponent } from '../model-selector/ai-model-selector.component';
import type { AiAttachment, AiEffort, AiEffortLevel, AiOption } from '../shared/ai-types';

export interface AiPromptSubmit {
  text: string;
  attachments: AiAttachment[];
}

/** Message field with attachments, model/effort selectors and send/stop action. */
@Component({
  selector: 'app-ai-prompt-input',
  standalone: true,
  imports: [
    FormsModule,
    ButtonModule,
    ChipModule,
    InputGroupModule,
    InputGroupAddonModule,
    TextareaModule,
    AiModelSelectorComponent,
  ],
  templateUrl: './ai-prompt-input.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiPromptInputComponent {
  readonly value = model('');
  readonly attachments = model<AiAttachment[]>([]);
  readonly selectedModel = model<string>('');
  readonly selectedEffort = model<AiEffortLevel>('medium');
  readonly models = input<AiOption[]>([]);
  readonly efforts = input<AiEffort[]>([]);
  readonly placeholder = input('Ask the agent...');
  readonly disabled = input(false);
  readonly streaming = input(false);

  readonly send = output<AiPromptSubmit>();
  readonly stop = output<void>();
  readonly attach = output<File[]>();

  readonly canSend = computed(
    () => !this.disabled() && !this.streaming() && this.value().trim().length > 0,
  );

  onEnter(event: Event): void {
    const keyboard = event as KeyboardEvent;
    if (keyboard.key === 'Enter' && !keyboard.shiftKey) {
      event.preventDefault();
      this.submit();
    }
  }

  submit(): void {
    if (!this.canSend()) {
      return;
    }
    this.send.emit({ text: this.value().trim(), attachments: this.attachments() });
    this.value.set('');
    this.attachments.set([]);
  }

  onFiles(event: Event): void {
    const input = event.target as HTMLInputElement;
    const files = Array.from(input.files ?? []);
    input.value = '';
    if (files.length > 0) {
      this.attach.emit(files);
    }
  }

  removeAttachment(id: string): void {
    this.attachments.update((current) => current.filter((item) => item.id !== id));
  }
}
