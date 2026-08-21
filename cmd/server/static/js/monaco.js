const STORAGE_KEY = "goprep-theme";

export function initTheme(els) {
  const saved = localStorage.getItem(STORAGE_KEY);
  const prefersLight = window.matchMedia("(prefers-color-scheme: light)").matches;
  const theme = saved || (prefersLight ? "light" : "dark");
  applyTheme(theme, els);

  els.btnTheme.addEventListener("click", () => {
    const current = document.documentElement.getAttribute("data-theme") || "dark";
    applyTheme(current === "dark" ? "light" : "dark", els);
  });
}

export function applyTheme(theme, els) {
  document.documentElement.setAttribute("data-theme", theme);
  localStorage.setItem(STORAGE_KEY, theme);
  els.iconSun.classList.toggle("hidden", theme !== "light");
  els.iconMoon.classList.toggle("hidden", theme === "light");

  if (stateEditor()) {
    monaco.editor.setTheme(theme === "light" ? "vs" : "vs-dark");
  }
}

function stateEditor() {
  return typeof monaco !== "undefined" && window.__goprepEditor;
}

export function syncMonacoTheme() {
  if (typeof monaco === "undefined") return;
  const theme = document.documentElement.getAttribute("data-theme") || "dark";
  monaco.editor.setTheme(theme === "light" ? "vs" : "vs-dark");
}

export function ensureSolutionEditor() {
  if (typeof monaco === "undefined") return null;
  if (window.__goprepSolutionEditor) return window.__goprepSolutionEditor;

  const theme = document.documentElement.getAttribute("data-theme") || "dark";
  const editor = monaco.editor.create(document.getElementById("solution-editor"), {
    value: "",
    language: "go",
    theme: theme === "light" ? "vs" : "vs-dark",
    readOnly: true,
    automaticLayout: true,
    minimap: { enabled: false },
    fontSize: 14,
    fontFamily: "'JetBrains Mono', ui-monospace, monospace",
    scrollBeyondLastLine: false,
    padding: { top: 8 },
    domReadOnly: true,
  });
  window.__goprepSolutionEditor = editor;
  return editor;
}

export function setSolutionEditorContent(content) {
  const editor = ensureSolutionEditor();
  if (!editor) return;
  editor.setValue(content || "");
  editor.setScrollTop(0);
  requestAnimationFrame(() => editor.layout());
}

export function layoutSolutionEditor() {
  if (window.__goprepSolutionEditor) {
    requestAnimationFrame(() => window.__goprepSolutionEditor.layout());
  }
}

const MARKER_OWNER = "goprep-gofmt";

export function clearEditorMarkers() {
  if (typeof monaco === "undefined" || !window.__goprepEditor) return;
  monaco.editor.setModelMarkers(window.__goprepEditor.getModel(), MARKER_OWNER, []);
}

export function highlightEditorError(line, column, message) {
  const editor = window.__goprepEditor;
  if (typeof monaco === "undefined" || !editor || !line) return;

  const model = editor.getModel();
  const col = column || 1;
  monaco.editor.setModelMarkers(model, MARKER_OWNER, [
    {
      startLineNumber: line,
      startColumn: col,
      endLineNumber: line,
      endColumn: model.getLineMaxColumn(line),
      message: message || "syntax error",
      severity: monaco.MarkerSeverity.Error,
    },
  ]);
  editor.revealLineInCenter(line);
  editor.setPosition({ lineNumber: line, column: col });
  editor.focus();
}

export function initMonaco(onReady) {
  const localPath = "/vendor/monaco/min/vs";
  const cdnPath = "https://cdn.jsdelivr.net/npm/monaco-editor@0.52.2/min/vs";

  function loadFrom(base) {
    require.config({ paths: { vs: base } });
    require(["vs/editor/editor.main"], () => {
      const theme = document.documentElement.getAttribute("data-theme") || "dark";
      const editor = monaco.editor.create(document.getElementById("editor"), {
        value: "",
        language: "go",
        theme: theme === "light" ? "vs" : "vs-dark",
        automaticLayout: true,
        minimap: { enabled: false },
        fontSize: 14,
        fontFamily: "'JetBrains Mono', ui-monospace, monospace",
        scrollBeyondLastLine: false,
        padding: { top: 8 },
      });
      window.__goprepEditor = editor;
      onReady(editor);
    });
  }

  if (typeof require !== "undefined") {
    loadFrom(localPath);
  } else {
    const script = document.createElement("script");
    script.src = `${cdnPath}/loader.js`;
    script.onload = () => loadFrom(cdnPath);
    document.head.appendChild(script);
  }
}
