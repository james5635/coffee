import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiSourcesComponent } from './ai-sources.component';

@Component({
  selector: 'app-ai-sources-demo',
  standalone: true,
  imports: [AiSourcesComponent],
  template: `
    <div class="max-w-sm p-4">
      <app-ai-sources
        [sources]="[
          { url: 'https://docs.astro.build/en/install-and-setup/', title: 'Install Astro' },
          { url: 'https://pnpm.io/cli/create', title: 'pnpm create' },
          { url: 'https://pnpm.io/cli/create', title: 'pnpm create' }
        ]"
      />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiSourcesDemoComponent {}
