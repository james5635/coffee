import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { MarkdownComponent } from 'ngx-markdown';

/** Renders streamed assistant markdown via ngx-markdown (Angular HTML sanitizer enabled). */
@Component({
  selector: 'app-ai-markdown',
  standalone: true,
  imports: [MarkdownComponent],
  templateUrl: './ai-markdown.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiMarkdownComponent {
  readonly content = input.required<string>();
}
