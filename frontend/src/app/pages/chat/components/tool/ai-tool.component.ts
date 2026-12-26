import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { ButtonModule } from '@openng/optimus-ui/button';
import { DrawerModule } from '@openng/optimus-ui/drawer';
import { AiCodeBlockComponent } from '../shared/ai-code-block.component';
import { AiTraceComponent } from '../shared/ai-trace.component';
import { toolStatus } from '../shared/ai-format';
import type { AiToolPart } from '../shared/ai-types';

/** Tool call line: running → collapsible output, error, or denial. */
@Component({
  selector: 'app-ai-tool',
  standalone: true,
  imports: [AiTraceComponent, AiCodeBlockComponent, ButtonModule, DrawerModule],
  template: `
    @if (denied()) {
      <app-ai-trace
        [collapsible]="false"
        icon="pi pi-ban"
        status="denied"
        [title]="'Denied ' + subject()"
      />
    } @else if (hasOutput()) {
      <app-ai-trace
        [collapsible]="!sheet()"
        [status]="status()"
        [icon]="icon()"
        [title]="title()"
        [defaultOpen]="defaultOpen()"
        [(open)]="open"
      >
        <app-ai-code-block
          [code]="outputText()"
          [destructive]="status() === 'error'"
          [language]="part().state === 'output-error' ? '' : 'text'"
          [wrap]="true"
        />
      </app-ai-trace>
      @if (sheet()) {
        <p-button
          label="View output"
          icon="pi pi-external-link"
          severity="secondary"
          [text]="true"
          size="small"
          (onClick)="openDrawer()"
        />
        <p-drawer [(visible)]="drawerVisible" [header]="subject()" position="right">
          <app-ai-code-block [code]="outputText()" [lineNumbers]="true" [wrap]="true" />
        </p-drawer>
      }
    } @else {
      <app-ai-trace
        [collapsible]="false"
        [status]="status()"
        [icon]="icon()"
        [title]="title()"
      />
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiToolComponent {
  readonly part = input.required<AiToolPart>();
  readonly streaming = input(false);
  readonly defaultOpen = input(false);
  readonly icon = input('pi pi-code');
  readonly open = model<boolean | undefined>(undefined);
  readonly drawerVisible = model(false);

  readonly status = computed(() => toolStatus(this.part(), this.streaming()));
  readonly denied = computed(
    () => this.status() === 'denied' || this.part().state === 'output-denied',
  );
  readonly hasOutput = computed(
    () => this.part().state === 'output-available' || this.part().state === 'output-error',
  );
  readonly sheet = computed(() => this.part().useSheet === true && this.hasOutput());
  readonly subject = computed(() => this.part().input?.command ?? this.part().label);
  readonly title = computed(() => {
    const state = this.status();
    const verb = state === 'error' ? 'Failed to run' : state === 'running' ? 'Running' : 'Ran';
    return `${verb} ${this.subject()}`;
  });
  openDrawer(): void {
    this.drawerVisible.set(true);
  }

  readonly outputText = computed(() => {
    const part = this.part();
    if (part.state === 'output-error') {
      return part.errorText ?? '';
    }
    return part.outputText ?? part.output?.stdout ?? part.output?.log ?? '';
  });
}
