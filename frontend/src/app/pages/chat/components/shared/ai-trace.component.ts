import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { AccordionModule } from '@openng/optimus-ui/accordion';
import type { AiStatus } from './ai-types';

const TRACE_PANEL = 'trace';

/**
 * Trace replacement: a single agent step line, optionally collapsible, with a
 * status icon, title, description and live status announcement while running.
 * Built on Optimus Accordion for keyboard navigation and ARIA wiring.
 */
@Component({
  selector: 'app-ai-trace',
  standalone: true,
  imports: [AccordionModule],
  templateUrl: './ai-trace.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: {
    '[attr.data-status]': 'status()',
    class: 'block',
  },
})
export class AiTraceComponent {
  readonly status = input<AiStatus>('success');
  readonly title = input.required<string>();
  readonly description = input('');
  readonly icon = input<string | undefined>(undefined);
  readonly collapsible = input(false);
  readonly running = input(false);
  readonly defaultOpen = input(false);
  /** Explicit user choice; undefined defers to running / defaultOpen. */
  readonly open = model<boolean | undefined>(undefined);

  readonly effectiveOpen = computed(
    () => this.open() ?? (this.running() ? true : this.defaultOpen()),
  );
  readonly accordionValue = computed<string | null>(() =>
    this.effectiveOpen() ? TRACE_PANEL : null,
  );
  readonly statusIcon = computed(() => this.icon() ?? this.defaultIcon());
  readonly statusLabel = computed(() => {
    switch (this.status()) {
      case 'running':
        return 'Running';
      case 'pending':
        return 'Pending';
      case 'error':
        return 'Failed';
      case 'denied':
        return 'Denied';
      default:
        return 'Completed';
    }
  });

  onValueChange(value: string | number | string[] | number[] | null | undefined): void {
    this.open.set(value === TRACE_PANEL);
  }

  private defaultIcon(): string {
    switch (this.status()) {
      case 'running':
        return 'pi pi-spin pi-spinner';
      case 'pending':
        return 'pi pi-circle';
      case 'error':
        return 'pi pi-times-circle';
      case 'denied':
        return 'pi pi-ban';
      default:
        return 'pi pi-check-circle';
    }
  }
}
