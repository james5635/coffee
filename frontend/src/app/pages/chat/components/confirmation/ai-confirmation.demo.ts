import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiConfirmationComponent } from './ai-confirmation.component';

@Component({
  selector: 'app-ai-confirmation-demo',
  standalone: true,
  imports: [AiConfirmationComponent],
  template: `
    <div class="flex max-w-md flex-col gap-3 p-4">
      <app-ai-confirmation
        title="Run rm -rf dist?"
        description="The command runs in this project."
        (approve)="result = 'approved'"
        (deny)="result = 'denied'"
      />
      <app-ai-confirmation title="Run build?" [busy]="true" />
      <p class="text-sm">Result: {{ result || 'pending' }}</p>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiConfirmationDemoComponent {
  result = '';
}
