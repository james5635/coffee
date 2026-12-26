import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { AiSuggestionComponent } from './ai-suggestion.component';

@Component({
  selector: 'app-ai-suggestion-demo',
  standalone: true,
  imports: [AiSuggestionComponent],
  template: `
    <div class="flex flex-col gap-4 p-4">
      <app-ai-suggestion
        [suggestions]="suggestions"
        [disabled]="false"
        (select)="last.set($event)"
      />
      <app-ai-suggestion [suggestions]="suggestions" [disabled]="true" />
      <p class="text-sm text-surface-600 dark:text-surface-400">Selected: {{ last() || 'none' }}</p>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiSuggestionDemoComponent {
  readonly suggestions = ['Add a dark mode toggle', 'Fix the failing build', 'Write tests for the form'];
  readonly last = signal('');
}
