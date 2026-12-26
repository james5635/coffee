import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  computed,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ButtonModule } from '@openng/optimus-ui/button';
import { TagModule } from '@openng/optimus-ui/tag';
import { timer } from 'rxjs';

/** Code Block replacement: themed preformatted output with copy and line numbers. */
@Component({
  selector: 'app-ai-code-block',
  standalone: true,
  imports: [ButtonModule, TagModule],
  templateUrl: './ai-code-block.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiCodeBlockComponent {
  readonly code = input.required<string>();
  readonly language = input('');
  readonly wrap = input(false);
  readonly lineNumbers = input(false);
  readonly destructive = input(false);
  readonly copied = output<void>();

  readonly copyState = signal<'idle' | 'copied' | 'error'>('idle');
  readonly lines = computed(() => this.code().split('\n'));
  private readonly destroyRef = inject(DestroyRef);

  copy(): void {
    const text = this.code();
    if (typeof navigator === 'undefined' || !navigator.clipboard?.writeText) {
      this.copyState.set('error');
      return;
    }
    navigator.clipboard.writeText(text).then(
      () => {
        this.copyState.set('copied');
        this.copied.emit();
        timer(2000)
          .pipe(takeUntilDestroyed(this.destroyRef))
          .subscribe(() => this.copyState.set('idle'));
      },
      () => this.copyState.set('error'),
    );
  }
}
