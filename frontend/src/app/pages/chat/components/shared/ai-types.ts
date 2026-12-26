/** Shared, presentational data model for the AI element patterns. */

export type AiStatus = 'pending' | 'running' | 'success' | 'error' | 'denied';

export type AiToolState =
  | 'input-streaming'
  | 'input-available'
  | 'approval-requested'
  | 'approval-responded'
  | 'output-available'
  | 'output-error'
  | 'output-denied';

export type AiFeedback = 'like' | 'dislike' | null;

export type AiEffortLevel = 'low' | 'medium' | 'high';

export interface AiSource {
  url: string;
  title?: string;
  description?: string;
}

export interface AiUsage {
  input: number;
  output: number;
  reasoning?: number;
  limit: number;
}

export interface AiAttachment {
  id: string;
  name: string;
}

export interface AiOption {
  id: string;
  name: string;
  group?: string;
}

export interface AiEffort {
  id: AiEffortLevel;
  name: string;
}

export interface AiPlanStep {
  title: string;
  status: 'done' | 'running' | 'pending';
}

export interface AiPlan {
  title: string;
  description?: string;
  steps: AiPlanStep[];
}

export interface AiTaskStep {
  title: string;
  status: 'done' | 'running' | 'error';
}

export interface AiTask {
  title: string;
  steps: AiTaskStep[];
}

export interface AiTodo {
  content: string;
  status: 'pending' | 'in_progress' | 'completed';
  description?: string;
}

export interface AiTest {
  name: string;
  status: 'passed' | 'failed' | 'skipped';
  error?: string;
}

export interface AiTestSuite {
  name: string;
  tests: AiTest[];
}

export interface AiFileNode {
  type: 'file' | 'folder';
  name: string;
  path: string;
  children?: AiFileNode[];
}

export interface AiToolInput {
  command?: string;
  query?: string;
  path?: string;
  deployment?: string;
  task?: string;
  todos?: AiTodo[];
}

export interface AiToolOutput {
  stdout?: string;
  log?: string;
  results?: AiSource[];
  files?: string[];
  exitCode?: number;
  suites?: AiTestSuite[];
  content?: string;
  path?: string;
  parts?: AiPart[];
  report?: string;
}

export interface AiToolPart {
  id: string;
  name: string;
  label: string;
  state: AiToolState;
  input?: AiToolInput;
  output?: AiToolOutput;
  errorText?: string;
  approved?: boolean;
  preliminary?: boolean;
  /** Streamed output for commands / terminals before the tool completes. */
  outputText?: string;
  exitCode?: number;
  suites?: AiTestSuite[];
  stack?: string;
  /** Show long output in a drawer instead of an inline code block. */
  useSheet?: boolean;
}

export interface AiSubagentRun {
  id: string;
  name: string;
  task: string;
  model?: string;
  tools?: string[];
  duration?: string;
  state: AiToolState;
  preliminary?: boolean;
  parts: AiPart[];
}

export type AiPart =
  | { type: 'text'; text: string }
  | { type: 'reasoning'; text: string; duration?: string; running?: boolean }
  | { type: 'tool'; tool: AiToolPart }
  | { type: 'subagent'; run: AiSubagentRun }
  | { type: 'plan'; id: string; data: AiPlan }
  | { type: 'task'; id: string; data: AiTask }
  | { type: 'todo'; data: AiTodo[] }
  | { type: 'checkpoint'; id: string; data: { label: string } }
  | { type: 'source'; url: string; title?: string; description?: string }
  | { type: 'terminal'; id: string; output: string };

export type AiMessageRole = 'user' | 'assistant' | 'system';

export interface AiMessage {
  id: string;
  role: AiMessageRole;
  parts: AiPart[];
  createdAt?: string;
  duration?: string;
  usage?: AiUsage;
}

export interface AiStackFrame {
  raw: string;
  name?: string;
  file?: string;
  lineNumber?: string;
  internal: boolean;
}

export interface AiStack {
  error: string;
  appFrames: AiStackFrame[];
  internalFrames: AiStackFrame[];
}
