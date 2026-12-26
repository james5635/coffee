import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import type { AiFileNode } from '../shared/ai-types';
import { AiFileTreeComponent } from './ai-file-tree.component';

@Component({
  selector: 'app-ai-file-tree-demo',
  standalone: true,
  imports: [AiFileTreeComponent],
  template: `
    <div class="max-w-xs p-4">
      <app-ai-file-tree [nodes]="files" [(selected)]="selected" />
      <p class="mt-2 text-xs text-surface-600 dark:text-surface-400">Selected: {{ selected() || 'none' }}</p>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiFileTreeDemoComponent {
  readonly selected = signal<string | undefined>(undefined);
  readonly files: AiFileNode[] = [
    {
      type: 'folder', name: 'app', path: 'app',
      children: [
        { type: 'file', name: 'layout.tsx', path: 'app/layout.tsx' },
        { type: 'file', name: 'page.tsx', path: 'app/page.tsx' },
      ],
    },
    {
      type: 'folder', name: 'components', path: 'components',
      children: [{ type: 'file', name: 'mode-toggle.tsx', path: 'components/mode-toggle.tsx' }],
    },
  ];
}
