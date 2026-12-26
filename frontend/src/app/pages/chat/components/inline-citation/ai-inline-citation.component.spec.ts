import { render, screen } from '@testing-library/angular';
import { describe, expect, it } from 'vitest';
import { AiInlineCitationComponent } from './ai-inline-citation.component';

describe('AiInlineCitationComponent', () => {
  it('renders a focusable hostname button for the source', async () => {
    await render(AiInlineCitationComponent, {
      inputs: {
        source: {
          url: 'https://nextjs.org/docs/app/getting-started/linking-and-navigating#streaming',
          title: 'Linking and Navigating',
          description: 'How App Router streams a route.',
        },
      },
    });
    expect(screen.getByLabelText('Source: Linking and Navigating')).toBeTruthy();
    expect(screen.getByText('nextjs.org')).toBeTruthy();
  });
});
