import {
  afterRenderEffect,
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  inject,
  input,
  output,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { ButtonModule } from '@openng/optimus-ui/button';

const BOTTOM_THRESHOLD = 48;

/** Anchor-aware scroll viewport: follows the live edge only when already there. */
@Component({
  selector: 'app-ai-scroll-container',
  standalone: true,
  imports: [ButtonModule],
  templateUrl: './ai-scroll-container.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'relative flex min-h-0 flex-1 flex-col' },
})
export class AiScrollContainerComponent {
  /** Increment when message content changes to trigger a possible auto-follow. */
  readonly revision = input(0);
  readonly autoFollow = input(true);
  readonly busy = input(false);
  readonly empty = input(false);
  readonly jumpToBottom = output<void>();

  readonly atBottom = signal(true);
  private readonly viewport = viewChild<ElementRef<HTMLElement>>('viewport');
  private readonly destroyRef = inject(DestroyRef);
  private resizeObserver: ResizeObserver | null = null;

  constructor() {
    afterRenderEffect(() => {
      const revision = this.revision();
      if (revision > 0 && this.autoFollow() && this.atBottom()) {
        this.scrollToBottom();
      }
      untracked(() => this.observeContent());
    });

    this.destroyRef.onDestroy(() => this.resizeObserver?.disconnect());
  }

  onScroll(): void {
    const element = this.viewport()?.nativeElement;
    if (!element) {
      return;
    }
    const distance = element.scrollHeight - element.scrollTop - element.clientHeight;
    this.atBottom.set(distance <= BOTTOM_THRESHOLD);
  }

  scrollToBottom(): void {
    const element = this.viewport()?.nativeElement;
    if (!element) {
      return;
    }
    element.scrollTop = element.scrollHeight;
    this.atBottom.set(true);
  }

  jump(): void {
    this.scrollToBottom();
    this.jumpToBottom.emit();
  }

  /** Follows height changes that land after render, such as async markdown parsing. */
  private observeContent(): void {
    if (this.resizeObserver || typeof ResizeObserver === 'undefined') {
      return;
    }
    const viewport = this.viewport()?.nativeElement;
    const content = viewport?.firstElementChild ?? viewport;
    if (!content) {
      return;
    }
    this.resizeObserver = new ResizeObserver(() => {
      if (this.autoFollow() && this.atBottom()) {
        this.scrollToBottom();
      }
    });
    this.resizeObserver.observe(content);
  }
}
