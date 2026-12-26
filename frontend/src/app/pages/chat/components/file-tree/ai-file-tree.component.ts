import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import type { TreeNode } from '@openng/optimus-ui/api';
import { TreeModule } from '@openng/optimus-ui/tree';
import type { TreeNodeSelectEvent } from '@openng/optimus-ui/types/tree';
import type { AiFileNode } from '../shared/ai-types';

type FileTreeNodeData = { path: string; type: 'file' | 'folder' };

/** Changed files rendered as an Optimus folder tree with selection. */
@Component({
  selector: 'app-ai-file-tree',
  standalone: true,
  imports: [TreeModule],
  template: `
    <p-tree
      [value]="treeNodes()"
      selectionMode="single"
      [attr.aria-label]="'Changed files'"
      (onNodeSelect)="onSelect($event)"
    />
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiFileTreeComponent {
  readonly nodes = input.required<AiFileNode[]>();
  readonly selected = model<string | undefined>(undefined);

  readonly treeNodes = computed<TreeNode<FileTreeNodeData>[]>(() =>
    this.nodes().map((node) => this.toTreeNode(node)),
  );

  onSelect(event: TreeNodeSelectEvent): void {
    const path = event.node.data?.path;
    if (typeof path === 'string') {
      this.selected.set(path);
    }
  }

  private toTreeNode(node: AiFileNode): TreeNode<FileTreeNodeData> {
    return {
      key: node.path,
      label: node.name,
      icon: node.type === 'folder' ? 'pi pi-folder' : 'pi pi-file',
      data: { path: node.path, type: node.type },
      expanded: node.type === 'folder',
      leaf: node.type === 'file',
      children: node.children?.map((child) => this.toTreeNode(child)),
    };
  }
}
