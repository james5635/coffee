import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiTerminalComponent } from './ai-terminal.component';

@Component({
  selector: 'app-ai-terminal-demo',
  standalone: true,
  imports: [AiTerminalComponent],
  template: `
    <div class="flex max-w-sm flex-col gap-3 p-4">
      <app-ai-terminal command="pnpm build" output="Compiling..." [running]="true" />
      <app-ai-terminal command="pnpm test" output="✓ 19 passed (19)" [exitCode]="0" />
      <app-ai-terminal command="pnpm lint" output="2 errors" [exitCode]="1" [defaultOpen]="true" />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiTerminalDemoComponent {}
