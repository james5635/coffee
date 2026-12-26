import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';
import { ButtonModule } from '@openng/optimus-ui/button';

/** One-click prompts shown above the prompt input. */
@Component({
  selector: 'app-ai-suggestion',
  standalone: true,
  imports: [ButtonModule],
  template: `
    <div
      class="flex gap-2 overflow-x-auto overscroll-x-contain pb-1"
      style="mask-image: linear-gradient(to right, black 90%, transparent 100%)"
      role="list"
      aria-label="Suggested prompts"
    >
      @for (suggestion of suggestions(); track suggestion) {
        <div role="listitem">
          <p-button
            [label]="suggestion"
            severity="secondary"
            [outlined]="true"
            size="small"
            styleClass="shrink-0 whitespace-nowrap"
            [disabled]="disabled()"
            (onClick)="select.emit(suggestion)"
          />
        </div>
      }
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiSuggestionComponent {
  readonly suggestions = input.required<string[]>();
  readonly disabled = input(false);
  readonly select = output<string>();
}
