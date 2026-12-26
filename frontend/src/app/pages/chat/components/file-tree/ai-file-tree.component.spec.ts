import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiFileTreeComponent } from './ai-file-tree.component';
import type { AiFileNode } from '../shared/ai-types';

const nodes: AiFileNode[] = [
  {
    type: 'folder', name: 'app', path: 'app',
    children: [{ type: 'file', name: 'layout.tsx', path: 'app/layout.tsx' }],
  },
  { type: 'file', name: 'next.config.ts', path: 'next.config.ts' },
];

describe('AiFileTreeComponent', () => {
  it('maps folders and files to Optimus tree nodes', async () => {
    const { fixture } = await render(AiFileTreeComponent, {
      inputs: { nodes },
    });
    expect(fixture.componentInstance.treeNodes()).toHaveLength(2);
    expect(fixture.componentInstance.treeNodes()[0].children).toHaveLength(1);
    expect(screen.getByText('app')).toBeTruthy();
  });
});
