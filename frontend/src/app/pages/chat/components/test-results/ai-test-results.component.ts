import { ChangeDetectionStrategy, Component, computed, input, model } from '@angular/core';
import { countTests, formatTestCounts } from '../shared/ai-format';
import { AiCodeBlockComponent } from '../shared/ai-code-block.component';
import { AiTraceComponent } from '../shared/ai-trace.component';
import type { AiStatus, AiTest, AiTestSuite } from '../shared/ai-types';

/** Test run summary expanding into suites, tests and failure details. */
@Component({
  selector: 'app-ai-test-results',
  standalone: true,
  imports: [AiTraceComponent, AiCodeBlockComponent],
  template: `
    @if (running()) {
      <app-ai-trace
        icon="pi pi-check-square"
        status="running"
        [title]="'Running ' + (command() || 'tests')"
        [collapsible]="false"
      />
    } @else {
      <app-ai-trace
        icon="pi pi-check-square"
        [title]="'Ran ' + formatTestCounts(summary())"
        [status]="summary().failed > 0 ? 'error' : 'success'"
        [collapsible]="true"
        [defaultOpen]="summary().failed > 0"
        [(open)]="open"
      >
        <div class="flex flex-col gap-1">
          @for (suite of suites(); track suite.name) {
            <app-ai-trace
              icon="pi pi-file"
              [title]="suite.name + ', ' + formatTestCounts(countTests([suite]))"
              [status]="countTests([suite]).failed > 0 ? 'error' : 'success'"
              [collapsible]="true"
              [defaultOpen]="countTests([suite]).failed > 0"
            >
              <div class="flex flex-col gap-1">
                @for (test of suite.tests; track test.name) {
                  @if (test.status === 'failed') {
                    <app-ai-trace
                      icon="pi pi-times-circle"
                      status="error"
                      [title]="test.name"
                      [collapsible]="!!test.error"
                      [defaultOpen]="true"
                    >
                      <app-ai-code-block [code]="test.error ?? ''" [destructive]="true" [wrap]="true" />
                    </app-ai-trace>
                  } @else {
                    <app-ai-trace
                      [icon]="testIcon(test)"
                      status="success"
                      [title]="test.status === 'skipped' ? 'Skipped ' + test.name : test.name"
                      [collapsible]="false"
                    />
                  }
                }
              </div>
            </app-ai-trace>
          }
        </div>
      </app-ai-trace>
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiTestResultsComponent {
  readonly suites = input.required<AiTestSuite[]>();
  readonly streaming = input(false);
  readonly errorText = input('');
  readonly command = input('');
  readonly open = model<boolean | undefined>(undefined);

  readonly summary = computed(() => countTests(this.suites()));
  readonly running = computed(() => this.streaming() && this.suites().length === 0);
  readonly status = computed<AiStatus>(() =>
    this.running() ? 'running' : this.summary().failed > 0 ? 'error' : 'success',
  );
  readonly countTests = countTests;
  readonly formatTestCounts = formatTestCounts;

  testIcon(test: AiTest): string {
    return test.status === 'skipped' ? 'pi pi-circle' : 'pi pi-check';
  }
}
