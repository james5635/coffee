import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { SelectModule } from '@openng/optimus-ui/select';
import type { AiEffort, AiEffortLevel, AiOption } from '../shared/ai-types';

/** Two Optimus Select menus: model (grouped by provider) and reasoning effort. */
@Component({
  selector: 'app-ai-model-selector',
  standalone: true,
  imports: [FormsModule, SelectModule],
  template: `
    <div class="flex items-center gap-2">
      @if (providers().length > 0) {
        <p-select
          inputId="ai-model-select"
          [options]="modelGroups()"
          optionGroupLabel="label"
          optionGroupChildren="items"
          optionLabel="name"
          optionValue="id"
          [ngModel]="model()"
          [ngModelOptions]="{ standalone: true }"
          (ngModelChange)="model.set($event)"
          [ariaLabel]="'Model: ' + currentModelName()"
          appendTo="body"
          styleClass="min-w-10"
        />
      }
      @if (showEffort() && efforts().length > 0) {
        <p-select
          inputId="ai-effort-select"
          [options]="efforts()"
          optionLabel="name"
          optionValue="id"
          [ngModel]="effort()"
          [ngModelOptions]="{ standalone: true }"
          (ngModelChange)="effort.set($event)"
          [ariaLabel]="'Effort: ' + currentEffortName()"
          appendTo="body"
          styleClass="min-w-10"
        />
      }
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiModelSelectorComponent {
  readonly providers = input<AiOption[]>([]);
  readonly efforts = input<AiEffort[]>([]);
  readonly showEffort = input(true);
  readonly model = model<string>('');
  readonly effort = model<AiEffortLevel>('medium');

  readonly modelGroups = computed(() => {
    const groups = new Map<string, AiOption[]>();
    for (const option of this.providers()) {
      const key = option.group ?? '';
      const items = groups.get(key) ?? [];
      items.push(option);
      groups.set(key, items);
    }
    return Array.from(groups, ([label, items]) => ({ label, items }));
  });

  readonly currentModelName = computed(
    () => this.providers().find((option) => option.id === this.model())?.name ?? this.model(),
  );
  readonly currentEffortName = computed(
    () => this.efforts().find((option) => option.id === this.effort())?.name ?? this.effort(),
  );
}
