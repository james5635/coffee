import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiStackTraceComponent } from './ai-stack-trace.component';

@Component({
  selector: 'app-ai-stack-trace-demo',
  standalone: true,
  imports: [AiStackTraceComponent],
  template: `
    <div class="max-w-sm p-4">
      <app-ai-stack-trace [trace]="stack" />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiStackTraceDemoComponent {
  readonly stack = [
    "TypeError: Cannot read properties of undefined (reading 'email')",
    '    at seedUsers (prisma/seed.ts:27:34)',
    '    at main (prisma/seed.ts:51:9)',
    '    at Module._compile (node:internal/modules/cjs/loader:1554:14)',
  ].join('\n');
}
