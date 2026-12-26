import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { AiTraceComponent } from '../shared/ai-trace.component';
import type { AiStatus, AiTodo } from '../shared/ai-types';

/** Todo list split into To do and Completed collapsible sections. */
@Component({
  selector: 'app-ai-queue',
  standalone: true,
  imports: [AiTraceComponent],
  template: `
    <div class="flex flex-col gap-1">
      @if (pending().length > 0) {
        <app-ai-trace
          icon="pi pi-list"
          [title]="pending().length + ' to do'"
          [collapsible]="true"
          [defaultOpen]="true"
        >
          <div class="flex flex-col gap-1">
            @for (todo of pending(); track todo.content) {
              <app-ai-trace
                [collapsible]="!!todo.description"
                [title]="todo.content"
                [icon]="todoIcon(todo.status)"
                [status]="todoStatus(todo)"
              >
                {{ todo.description }}
              </app-ai-trace>
            }
          </div>
        </app-ai-trace>
      }
      @if (completed().length > 0) {
        <app-ai-trace
          icon="pi pi-list-check"
          [title]="completed().length + ' completed'"
          [collapsible]="true"
          [defaultOpen]="false"
        >
          <div class="flex flex-col gap-1">
            @for (todo of completed(); track todo.content) {
              <app-ai-trace
                [collapsible]="!!todo.description"
                [title]="todo.content"
                icon="pi pi-check-circle"
                status="success"
              >
                {{ todo.description }}
              </app-ai-trace>
            }
          </div>
        </app-ai-trace>
      }
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiQueueComponent {
  readonly todos = input.required<AiTodo[]>();
  readonly streaming = input(false);

  readonly pending = computed(() => this.todos().filter((t) => t.status !== 'completed'));
  readonly completed = computed(() => this.todos().filter((t) => t.status === 'completed'));

  todoIcon(status: AiTodo['status']): string {
    if (status === 'in_progress') {
      return 'pi pi-circle-on';
    }
    return 'pi pi-circle';
  }

  todoStatus(todo: AiTodo): AiStatus {
    return todo.status === 'in_progress' && this.streaming() ? 'running' : 'pending';
  }
}
