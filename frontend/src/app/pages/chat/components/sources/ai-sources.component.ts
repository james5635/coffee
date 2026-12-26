import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { dedupeSources } from '../shared/ai-format';
import { AiTraceComponent } from '../shared/ai-trace.component';
import type { AiSource } from '../shared/ai-types';

/** Collapsible list of unique links used for an assistant reply. */
@Component({
  selector: 'app-ai-sources',
  standalone: true,
  imports: [AiTraceComponent],
  template: `
    <app-ai-trace
      icon="pi pi-globe"
      [title]="'Used ' + sources().length + ' sources'"
      [collapsible]="true"
      [defaultOpen]="defaultOpen()"
      [(open)]="open"
    >
      <div class="flex flex-col gap-1">
        @for (source of sources(); track source.url) {
          <a
            [href]="source.url"
            target="_blank"
            rel="noreferrer"
            class="inline-flex items-center gap-2 text-sm text-surface-900 hover:underline dark:text-surface-0"
          >
            <i class="pi pi-globe text-xs" aria-hidden="true"></i>
            <span>{{ source.title || source.url }}<span class="sr-only"> (opens in a new tab)</span></span>
            <i class="pi pi-external-link text-xs" aria-hidden="true"></i>
          </a>
        }
      </div>
    </app-ai-trace>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiSourcesComponent {
  readonly inputSources = input<AiSource[]>([], { alias: 'sources' });
  readonly defaultOpen = input(true);
  readonly open = model<boolean | undefined>(undefined);

  readonly sources = computed(() => dedupeSources(this.inputSources()));
}
