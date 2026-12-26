import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';
import { ButtonModule } from '@openng/optimus-ui/button';
import { DividerModule } from '@openng/optimus-ui/divider';

/** Separator marker in the thread that can restore to that turn. */
@Component({
  selector: 'app-ai-checkpoint',
  standalone: true,
  imports: [ButtonModule, DividerModule],
  template: `
    <p-divider align="center" layout="horizontal" styleClass="my-2">
      <div class="inline-flex items-center gap-2 text-xs text-surface-600 dark:text-surface-400">
        <span>{{ label() }}</span>
        @if (canRestore()) {
          <p-button
            size="small"
            severity="secondary"
            [outlined]="true"
            [label]="restoreLabel()"
            [ariaLabel]="'Restore to ' + label()"
            (onClick)="restore.emit()"
          />
        }
      </div>
    </p-divider>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiCheckpointComponent {
  readonly label = input.required<string>();
  readonly canRestore = input(false);
  readonly restoreLabel = input('Restore');
  readonly restore = output<void>();
}
