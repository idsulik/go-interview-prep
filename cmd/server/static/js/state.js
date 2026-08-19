export const state = {
  tasks: [],
  allTasks: [],
  current: null,
  editor: null,
  savedContent: "",
  dirty: false,
  revealNext: false,
  running: false,
  progressStale: true,
  progressData: null,
  outputMode: "friendly",
  output: createOutputState(),
  searchQuery: "",
};

export function createOutputState() {
  return {
    raw: "",
    tests: new Map(),
    packageOutput: "",
    packageStatus: null,
    message: null,
    done: false,
    counts: { pass: 0, fail: 0, skip: 0 },
    totalElapsed: 0,
  };
}

export function resetOutput(message = null) {
  state.output = createOutputState();
  if (message) {
    state.output.message = { kind: "info", text: message };
  }
}

export function setDirty(dirty) {
  state.dirty = dirty;
}

export function isDirty() {
  if (!state.current || !state.editor) return false;
  return state.editor.getValue() !== state.savedContent;
}

export function markSaved() {
  if (state.editor) {
    state.savedContent = state.editor.getValue();
  }
  state.dirty = false;
}

export function formatStatus(status) {
  if (status === "unknown") return "not checked";
  return status;
}

export function escapeHTML(text) {
  return text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

export function formatElapsed(seconds) {
  if (!seconds || seconds < 0.001) return "";
  if (seconds < 1) return `${Math.round(seconds * 1000)}ms`;
  return `${seconds.toFixed(2)}s`;
}
