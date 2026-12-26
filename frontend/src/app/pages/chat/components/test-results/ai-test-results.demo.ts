import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiTestResultsComponent } from './ai-test-results.component';

@Component({
  selector: 'app-ai-test-results-demo',
  standalone: true,
  imports: [AiTestResultsComponent],
  template: `
    <div class="flex max-w-sm flex-col gap-3 p-4">
      <app-ai-test-results [suites]="[]" [streaming]="true" command="pnpm test checkout" />
      <app-ai-test-results [suites]="failing" [streaming]="false" />
      <app-ai-test-results [suites]="passing" [streaming]="false" />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiTestResultsDemoComponent {
  readonly failing = [
    {
      name: 'payment.test.ts',
      tests: [
        { name: 'charges the saved card', status: 'passed' as const },
        { name: 'retries a declined card', status: 'failed' as const, error: 'Expected 2 charge attempts, received 1' },
        { name: 'refunds', status: 'skipped' as const },
      ],
    },
  ];
  readonly passing = [
    { name: 'cart.test.ts', tests: [{ name: 'adds an item', status: 'passed' as const }] },
  ];
}
