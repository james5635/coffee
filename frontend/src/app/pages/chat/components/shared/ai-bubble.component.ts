import { ChangeDetectionStrategy, Component, input } from '@angular/core';

/** User-turn bubble styled with Optimus surface tokens. */
@Component({
  selector: 'app-ai-bubble',
  standalone: true,
  template: `
    <div
      class="max-w-[85%] rounded-xl px-3.5 py-2.5 text-sm leading-relaxed"
      [class.bg-surface-100]="variant() === 'muted'"
      [class.dark:bg-surface-800]="variant() === 'muted'"
      [class.bg-primary-50]="variant() === 'default'"
      [class.dark:bg-surface-800]="variant() === 'default'"
      [class.text-surface-900]="true"
      [class.dark:text-surface-0]="true"
      [class.ml-auto]="align() === 'end'"
    >
      <ng-content />
    </div>
  `,
  host: { class: 'block' },
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiBubbleComponent {
  readonly align = input<'start' | 'end'>('start');
  readonly variant = input<'default' | 'muted'>('default');
}
