import { ChangeDetectionStrategy, Component } from '@angular/core';
import { AiInlineCitationComponent } from './ai-inline-citation.component';

@Component({
  selector: 'app-ai-inline-citation-demo',
  standalone: true,
  imports: [AiInlineCitationComponent],
  template: `
    <div class="flex max-w-sm flex-col gap-3 p-6 text-sm leading-relaxed">
      <p>
        Next.js streams a route in chunks, so the page shows up before every request finishes.
        <app-ai-inline-citation [source]="streaming" />
      </p>
      <p>
        Wrap a slow part in a Suspense boundary and React sends the fallback first.
        <app-ai-inline-citation [source]="suspense" />
      </p>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AiInlineCitationDemoComponent {
  readonly streaming = {
    url: 'https://nextjs.org/docs/app/getting-started/linking-and-navigating#streaming',
    title: 'Linking and Navigating',
    description: 'How the App Router streams a route to the browser.',
  };
  readonly suspense = {
    url: 'https://react.dev/reference/react/Suspense',
    title: '<Suspense>',
    description: 'Display a fallback until children have finished loading.',
  };
}
