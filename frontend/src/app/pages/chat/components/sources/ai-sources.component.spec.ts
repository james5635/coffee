import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiSourcesComponent } from './ai-sources.component';

describe('AiSourcesComponent', () => {
  it('dedupes source urls by the dedupe helper', async () => {
    const { fixture } = await render(AiSourcesComponent, {
      inputs: {
        sources: [
          { url: 'https://docs.astro.build', title: 'Install Astro' },
          { url: 'https://docs.astro.build', title: 'Install Astro' },
          { url: 'https://pnpm.io/cli/create', title: 'pnpm create' },
        ],
      },
    });
    expect(screen.getByText('Used 2 sources')).toBeTruthy();
    expect(fixture.componentInstance.sources()).toHaveLength(2);
  });
});
