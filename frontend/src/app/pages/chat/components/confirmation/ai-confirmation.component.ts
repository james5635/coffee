import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';
import { ButtonModule } from '@openng/optimus-ui/button';
import { MessageModule } from '@openng/optimus-ui/message';

/** Yes/no approval prompt shown before a tool runs. */
@Component({
  selector: 'app-ai-confirmation',
  standalone: true,
  imports: [ButtonModule, MessageModule],
  template: `
    <p-message severity="warn" [icon]="icon()" styleClass="w-full">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-col gap-0.5">
          <span class="font-medium">{{ title() }}</span>
          @if (description()) {
            <span class="text-xs text-surface-600 dark:text-surface-400">{{ description() }}</span>
          }
        </div>
        <div class="flex items-center gap-2">
          <p-button
            [label]="denyLabel()"
            severity="secondary"
            [outlined]="true"
            size="small"
            [disabled]="busy()"
            (onClick)="deny.emit()"
          />
          <p-button
            [label]="approveLabel()"
            size="small"
            [loading]="busy()"
            (onClick)="approve.emit()"
          />
        </div>
      </div>
    </p-message>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiConfirmationComponent {
  readonly title = input.required<string>();
  readonly description = input('');
  readonly icon = input('pi pi-code');
  readonly approveLabel = input('Approve');
  readonly denyLabel = input('Deny');
  readonly busy = input(false);
  readonly approve = output<void>();
  readonly deny = output<void>();
}
