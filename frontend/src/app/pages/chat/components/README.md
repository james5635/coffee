## AI Element Patterns

Optimus UI adapts 21 AI element patterns from [shadcn/ui](https://ui.shadcn.com/docs/ai-elements) for building agentic interfaces.

All patterns are implemented as standalone, OnPush, signal-based Angular components built on `@openng/optimus-ui@2.2.3`. Import everything from [`index.ts`](./index.ts). Shared primitives: `AiTraceComponent` (collapsible agent step), `AiCodeBlockComponent`, `AiBubbleComponent`, `AiMarkdownComponent`, `AiHoverCardComponent`, `AiScrollContainerComponent`; shared types in [`ai-types.ts`](./shared/ai-types.ts). Each pattern has unit tests and a `*.demo.ts` covering its states. Visit `/chat-demo` for a mock streaming conversation and the pattern gallery.

Status legend: ✅ implemented · ⚠️ implemented with noted differences from the React source.

### Conversation

| Pattern | Purpose | Status |
| --- | --- | --- |
| [Chat](https://ui.shadcn.com/docs/ai-elements/base/chat) | Message thread that holds scroll position during streaming | ✅ |
| [Message](https://ui.shadcn.com/docs/ai-elements/base/message) | A single user or agent turn, with actions | ✅ |
| [Prompt Input](https://ui.shadcn.com/docs/ai-elements/base/prompt-input) | Text field with attachments and send button | ✅ |
| [Suggestion](https://ui.shadcn.com/docs/ai-elements/base/suggestion) | One-click prompt | ✅ |
| [Checkpoint](https://ui.shadcn.com/docs/ai-elements/base/checkpoint) | Restore point in the conversation | ✅ |
| [Model Selector](https://ui.shadcn.com/docs/ai-elements/base/model-selector) | Model and reasoning effort menus | ⚠️ `p-select` menus instead of DropdownMenu radio groups |
| [Context](https://ui.shadcn.com/docs/ai-elements/base/context) | Context window usage | ⚠️ hover/focus `p-popover` instead of HoverCard |

### Reasoning and Planning

| Pattern | Purpose | Status |
| --- | --- | --- |
| [Reasoning](https://ui.shadcn.com/docs/ai-elements/base/reasoning) | Streamed agent thinking | ✅ |
| [Chain of Thought](https://ui.shadcn.com/docs/ai-elements/base/chain-of-thought) | Expandable summary of the steps taken | ✅ |
| [Plan](https://ui.shadcn.com/docs/ai-elements/base/plan) | Intended steps and progress | ✅ |
| [Task](https://ui.shadcn.com/docs/ai-elements/base/task) | Steps shown as they happen | ✅ |
| [Queue](https://ui.shadcn.com/docs/ai-elements/base/queue) | Pending and completed todos | ✅ |
| [Subagent](https://ui.shadcn.com/docs/ai-elements/base/subagent) | Delegated run, with tool calls and result | ✅ |

### Tools and Output

| Pattern | Purpose | Status |
| --- | --- | --- |
| [Tool](https://ui.shadcn.com/docs/ai-elements/base/tool) | Tool call from input to output | ⚠️ long output uses `p-drawer` instead of Sheet |
| [Confirmation](https://ui.shadcn.com/docs/ai-elements/base/confirmation) | Approve or deny a tool before it runs | ⚠️ `p-message` with action buttons instead of `Item` |
| [Terminal](https://ui.shadcn.com/docs/ai-elements/base/terminal) | Command with streamed output | ⚠️ read-only code block; ANSI colors and interactive `p-terminal` not used |
| [Test Results](https://ui.shadcn.com/docs/ai-elements/base/test-results) | Test suites and failures | ✅ |
| [Stack Trace](https://ui.shadcn.com/docs/ai-elements/base/stack-trace) | Failed tool call and its stack frames | ✅ |
| [File Tree](https://ui.shadcn.com/docs/ai-elements/base/file-tree) | Changed files as a folder tree | ⚠️ uses `p-tree` with selection binding |

### Citations

| Pattern | Purpose | Status |
| --- | --- | --- |
| [Sources](https://ui.shadcn.com/docs/ai-elements/base/sources) | Links used for a reply | ✅ |
| [Inline Citation](https://ui.shadcn.com/docs/ai-elements/base/inline-citation) | In-sentence source with hover preview | ⚠️ hover/focus `p-popover` instead of HoverCard |

### Shared differences from the React sources

- No motion library (`motion/react`) or Shimmer; open/close transitions use CSS and respect `prefers-reduced-motion`.
- Markdown uses a dependency-free parser (`ai-format.ts`) with bold, inline code, links, lists and fenced code routed to `AiCodeBlockComponent`; no Streamdown or syntax highlighting.
- Components are presentational only: no AI SDK transport, HTTP, or LLM calls inside components. Streaming state comes in through inputs and user actions go out through outputs.
