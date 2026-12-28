import { vi } from 'vitest';

/** Stubs the Prism and ClipboardJS browser globals loaded via angular.json scripts. */
export function stubChatMarkdownGlobals(): void {
  vi.stubGlobal(
    'ClipboardJS',
    class ClipboardJSStub {
      constructor(_selector: Element | string, _options?: { text?: () => string }) {}
      destroy(): void {}
    },
  );
  vi.stubGlobal('Prism', { highlightAllUnder: vi.fn() });
}
