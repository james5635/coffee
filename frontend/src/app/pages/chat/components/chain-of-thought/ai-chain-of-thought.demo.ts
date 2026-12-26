import { ChangeDetectionStrategy, Component } from '@angular/core';
import type { AiToolPart } from '../shared/ai-types';
import { AiChainOfThoughtComponent } from './ai-chain-of-thought.component';

@Component({
  selector: 'app-ai-chain-of-thought-demo',
  standalone: true,
  imports: [AiChainOfThoughtComponent],
  template: `
    <div class="flex max-w-sm flex-col gap-3 p-4">
      <app-ai-chain-of-thought [steps]="steps" [streaming]="true" [answering]="false" />
      <app-ai-chain-of-thought [steps]="steps" [streaming]="false" [answering]="true" />
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiChainOfThoughtDemoComponent {
  readonly steps: AiToolPart[] = [
    {
      id: '1', name: 'readBuildLog', label: 'Read the build log', state: 'output-available',
      input: { deployment: 'dpl_8Kx2' }, output: { log: 'install 41s\ncompile 38s\nimages 3m 52s' },
    },
    {
      id: '2', name: 'searchWeb', label: 'Search the web', state: 'output-available',
      input: { query: 'next.js image cache key' },
      output: { results: [{ url: 'https://nextjs.org/docs', title: 'Image component' }] },
    },
    {
      id: '3', name: 'searchCode', label: 'Search the code', state: 'output-available',
      input: { query: 'cacheKey' }, output: { files: ['next.config.ts'] },
    },
  ];
}
