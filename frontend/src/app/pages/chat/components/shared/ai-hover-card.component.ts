import { ChangeDetectionStrategy, Component, input } from '@angular/core';
import { PrimeTemplate } from '@openng/optimus-ui/api';
import { ButtonModule } from '@openng/optimus-ui/button';
import { Popover, PopoverModule } from '@openng/optimus-ui/popover';

/** HoverCard replacement: a focusable Optimus button with a hover/focus popover. */
@Component({
  selector: 'app-ai-hover-card',
  standalone: true,
  imports: [ButtonModule, PopoverModule, PrimeTemplate],
  templateUrl: './ai-hover-card.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiHoverCardComponent {
  readonly label = input.required<string>();
  readonly openDelay = input(10);
  readonly closeDelay = input(100);
  readonly outlined = input(true);
  readonly severity = input<'primary' | 'secondary' | 'contrast'>('secondary');
  readonly ariaLabel = input<string | undefined>(undefined);

  private openTimer: ReturnType<typeof setTimeout> | undefined;
  private closeTimer: ReturnType<typeof setTimeout> | undefined;

  onEnter(event: Event, popover: Popover): void {
    this.clearTimers();
    this.openTimer = setTimeout(() => popover.show(event), this.openDelay());
  }

  onLeave(popover: Popover): void {
    this.clearTimers();
    this.closeTimer = setTimeout(() => popover.hide(), this.closeDelay());
  }

  private clearTimers(): void {
    clearTimeout(this.openTimer);
    clearTimeout(this.closeTimer);
  }
}
