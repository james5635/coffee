import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { AiCodeBlockComponent } from './ai-code-block.component';
import {
  parseInline,
  parseMarkdownBlocks,
  type AiInlineToken,
  type AiMarkdownBlock,
} from './ai-format';

/** Safe, dependency-free markdown renderer for streamed assistant replies. */
@Component({
  selector: 'app-ai-markdown',
  standalone: true,
  imports: [AiCodeBlockComponent],
  templateUrl: './ai-markdown.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiMarkdownComponent {
  readonly content = input.required<string>();
  readonly blocks = computed<AiMarkdownBlock[]>(() => parseMarkdownBlocks(this.content()));

  inline(text: string): AiInlineToken[] {
    return parseInline(text);
  }
}
