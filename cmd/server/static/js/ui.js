import { state, formatStatus, resetOutput, markSaved } from "./state.js";
import { renderMarkdown } from "./markdown.js";
import { getFilteredTasks, getAdjacentTask } from "./routing.js";
import { syncOutputVisibility } from "./output.js";
import { setSolutionEditorContent, layoutSolutionEditor } from "./monaco.js";

const sectionLoading = {};

export function getElements() {
  return {
    statusBar: document.getElementById("status-bar"),
    progressSummary: document.getElementById("progress-summary"),
    progressPill: document.getElementById("progress-pill"),
    pillFill: document.getElementById("pill-fill"),
    pillText: document.getElementById("pill-text"),
    taskList: document.getElementById("task-list"),
    taskCount: document.getElementById("task-count"),
    welcome: document.getElementById("welcome"),
    taskDetail: document.getElementById("task-detail"),
    taskTitle: document.getElementById("task-title"),
    taskBadges: document.getElementById("task-badges"),
    btnHint: document.getElementById("btn-hint"),
    saveIndicator: document.getElementById("save-indicator"),
    btnHintClose: document.getElementById("btn-hint-close"),
    hintPanel: document.getElementById("hint-panel"),
    taskHint: document.getElementById("task-hint"),
    btnSolution: document.getElementById("btn-solution"),
    btnSolutionClose: document.getElementById("btn-solution-close"),
    solutionView: document.getElementById("solution-view"),
    solutionEditor: document.getElementById("solution-editor"),
    btnTheory: document.getElementById("btn-theory"),
    theoryView: document.getElementById("theory-view"),
    theoryContent: document.getElementById("theory-content"),
    testOutputFriendly: document.getElementById("test-output-friendly"),
    testOutputRaw: document.getElementById("test-output-raw"),
    filterSearch: document.getElementById("filter-search"),
    filterTopic: document.getElementById("filter-topic"),
    filterLevel: document.getElementById("filter-level"),
    filterType: document.getElementById("filter-type"),
    filterStatus: document.getElementById("filter-status"),
    btnRunTask: document.getElementById("btn-run-task"),
    btnRunMenu: document.getElementById("btn-run-menu"),
    runMenu: document.getElementById("run-menu"),
    btnRunTopic: document.getElementById("btn-run-topic"),
    btnRunRace: document.getElementById("btn-run-race"),
    btnReset: document.getElementById("btn-reset"),
    btnReveal: document.getElementById("btn-reveal"),
    btnRefreshProgress: document.getElementById("btn-refresh-progress"),
    btnOutputFriendly: document.getElementById("btn-output-friendly"),
    btnOutputRaw: document.getElementById("btn-output-raw"),
    btnPrevTask: document.getElementById("btn-prev-task"),
    btnNextTask: document.getElementById("btn-next-task"),
    btnTheme: document.getElementById("btn-theme"),
    iconSun: document.getElementById("icon-sun"),
    iconMoon: document.getElementById("icon-moon"),
    btnSidebarToggle: document.getElementById("btn-sidebar-toggle"),
    btnFiltersMore: document.getElementById("btn-filters-more"),
    filtersExtra: document.getElementById("filters-extra"),
    sidebar: document.getElementById("sidebar"),
    splitHandle: document.getElementById("split-handle"),
    editorPanel: document.getElementById("editor-panel"),
    editorWorkspace: document.getElementById("editor-workspace"),
    outputPanel: document.getElementById("output-panel"),
    btnEditorFs: document.getElementById("btn-editor-fs"),
    iconFsEnter: document.getElementById("icon-fs-enter"),
    iconFsExit: document.getElementById("icon-fs-exit"),
  };
}

export function setSectionLoading(section, loading, label = "Loading…") {
  const body = document.querySelector(`[data-section="${section}"]`);
  if (!body) return;

  if (loading) {
    sectionLoading[section] = (sectionLoading[section] || 0) + 1;
  } else {
    sectionLoading[section] = Math.max(0, (sectionLoading[section] || 0) - 1);
  }

  const active = sectionLoading[section] > 0;
  const loader = body.querySelector(".section-loader");
  const labelEl = loader?.querySelector(".loader-label");

  body.classList.toggle("is-loading", active);
  if (loader) {
    loader.classList.toggle("hidden", !active);
    loader.setAttribute("aria-hidden", active ? "false" : "true");
  }
  if (labelEl && loading) {
    labelEl.textContent = label;
  }
  if (section === "output") {
    syncOutputVisibility({
      outputPanel: document.getElementById("output-panel"),
      splitHandle: document.getElementById("split-handle"),
      editorPanel: document.getElementById("editor-panel"),
    }, loading);
  }
}

export async function withSectionLoading(section, label, fn) {
  setSectionLoading(section, true, label);
  try {
    return await fn();
  } finally {
    setSectionLoading(section, false);
  }
}

export function setStatus(els, text, kind = "") {
  els.statusBar.textContent = text;
  els.statusBar.className = "status-bar" + (kind ? ` ${kind}` : "");
}

export function setRunning(els, running) {
  state.running = running;
  const disabled = running;
  els.btnRunTask.disabled = disabled;
  els.btnRunMenu.disabled = disabled;
  els.btnRunTopic.disabled = disabled;
  els.btnRunRace.disabled = disabled;
  if (disabled) {
    setRunMenuOpen(els, false);
  }
  els.btnReset.disabled = disabled;
  els.btnReveal.disabled = disabled;
  els.btnSolution.disabled = disabled;
  els.btnRefreshProgress.disabled = disabled;
  els.btnPrevTask.disabled = disabled;
  els.btnNextTask.disabled = disabled;
}

export function clearSectionLoading() {
  document.querySelectorAll("[data-section]").forEach((body) => {
    const section = body.getAttribute("data-section");
    sectionLoading[section] = 0;
    body.classList.remove("is-loading");
    const loader = body.querySelector(".section-loader");
    if (loader) {
      loader.classList.add("hidden");
      loader.setAttribute("aria-hidden", "true");
    }
  });
}

function badge(text, className = "") {
  const span = document.createElement("span");
  span.className = `badge ${className}`.trim();
  span.textContent = text;
  return span;
}

export function renderProgressPill(els, data) {
  if (!data || !data.total) {
    els.pillText.textContent = "Progress unknown";
    els.pillFill.style.width = "0%";
    return;
  }
  const pct = data.total.total > 0 ? Math.round((data.total.solved / data.total.total) * 100) : 0;
  els.pillFill.style.width = `${pct}%`;
  els.pillText.textContent = `${data.total.solved}/${data.total.total} solved (${pct}%)`;
}

export function renderProgress(els, data) {
  state.progressStale = data.stale;
  state.progressData = data;
  renderProgressPill(els, data);

  const bars = data.topics.map((topic) => {
    const pct = topic.total > 0 ? Math.round((topic.solved / topic.total) * 100) : 0;
    return `
      <div class="progress-row">
        <span class="topic-name" title="${topic.topic}">${topic.topic}</span>
        <div class="bar-track"><div class="bar-fill" style="width:${pct}%"></div></div>
        <span class="bar-count">${topic.solved}/${topic.total}</span>
      </div>`;
  }).join("");

  const rows = data.topics.map((topic) => {
    const levels = ["easy", "medium", "hard"]
      .map((l) => `${topic.levels[l].solved}/${topic.levels[l].total}`)
      .join("</td><td>");
    return `<tr><td>${topic.topic}</td><td>${topic.solved}/${topic.total}</td><td>${levels}</td></tr>`;
  }).join("");

  const totalLevels = ["easy", "medium", "hard"]
    .map((l) => `${data.total.levels[l].solved}/${data.total.levels[l].total}`)
    .join("</td><td>");

  const meta = data.stale
    ? "<p class='progress-meta'>Not checked yet. Click <strong>Refresh</strong> to run all tests (1–2 min).</p>"
    : `<p class='progress-meta'>Updated ${data.updated_at ? new Date(data.updated_at).toLocaleString() : "recently"}</p>`;

  els.progressSummary.innerHTML = `
    ${meta}
    <div class="progress-bars">${bars}</div>
    <table>
      <thead>
        <tr><th>Topic</th><th>Solved</th><th>Easy</th><th>Med</th><th>Hard</th></tr>
      </thead>
      <tbody>
        ${rows}
        <tr><td><strong>TOTAL</strong></td><td>${data.total.solved}/${data.total.total}</td><td>${totalLevels}</td></tr>
      </tbody>
    </table>`;
}

export function populateTopicFilter(els) {
  const topics = [...new Set(state.allTasks.map((t) => t.topic))].sort();
  const current = els.filterTopic.value;
  els.filterTopic.innerHTML = '<option value="">All</option>';
  topics.forEach((topic) => {
    const opt = document.createElement("option");
    opt.value = topic;
    opt.textContent = topic;
    els.filterTopic.appendChild(opt);
  });
  if (topics.includes(current)) {
    els.filterTopic.value = current;
  }
}

const COLLAPSED_TOPICS_KEY = "goprep-collapsed-topics";

function loadCollapsedTopics() {
  try {
    const raw = localStorage.getItem(COLLAPSED_TOPICS_KEY);
    if (!raw) return new Set();
    const parsed = JSON.parse(raw);
    return new Set(Array.isArray(parsed) ? parsed : []);
  } catch {
    return new Set();
  }
}

function saveCollapsedTopics(topics) {
  localStorage.setItem(COLLAPSED_TOPICS_KEY, JSON.stringify([...topics]));
}

function isTopicCollapsed(topic) {
  if (state.current && state.current.topic === topic) return false;
  return loadCollapsedTopics().has(topic);
}

function toggleTopicCollapsed(topic) {
  const collapsed = loadCollapsedTopics();
  if (collapsed.has(topic)) collapsed.delete(topic);
  else collapsed.add(topic);
  saveCollapsedTopics(collapsed);
}

function groupTasksByTopic(tasks) {
  const groups = [];
  let current = null;
  for (const task of tasks) {
    if (!current || current.topic !== task.topic) {
      current = { topic: task.topic, tasks: [] };
      groups.push(current);
    }
    current.tasks.push(task);
  }
  return groups;
}

export function renderTaskList(els) {
  const tasks = getFilteredTasks();
  els.taskList.innerHTML = "";
  els.taskCount.textContent = tasks.length ? `${tasks.length} tasks` : "";

  if (tasks.length === 0) {
    els.taskList.innerHTML = "<li class='muted' style='padding:0.65rem'>No tasks match filters.</li>";
    updateNavButtons(els);
    return;
  }

  for (const group of groupTasksByTopic(tasks)) {
    const collapsed = isTopicCollapsed(group.topic);
    const header = document.createElement("li");
    header.className = "task-group-header";
    header.setAttribute("role", "button");
    header.setAttribute("tabindex", "0");
    header.setAttribute("aria-expanded", collapsed ? "false" : "true");
    header.setAttribute("aria-label", `${group.topic} tasks`);

    const title = document.createElement("span");
    title.className = "task-group-title";
    const chevron = document.createElement("span");
    chevron.className = "task-group-chevron";
    chevron.setAttribute("aria-hidden", "true");
    const label = document.createElement("span");
    label.textContent = group.topic;
    title.append(chevron, label);
    header.append(title);

    const toggle = () => {
      toggleTopicCollapsed(group.topic);
      renderTaskList(els);
    };
    header.addEventListener("click", toggle);
    header.addEventListener("keydown", (e) => {
      if (e.key === "Enter" || e.key === " ") {
        e.preventDefault();
        toggle();
      }
    });
    els.taskList.appendChild(header);

    for (const task of group.tasks) {
      const li = document.createElement("li");
      if (collapsed) li.classList.add("group-collapsed");
      if (state.current && state.current.topic === task.topic && state.current.number === task.number) {
        li.classList.add("active");
      }

      const line = document.createElement("div");
      line.className = "task-line";
      const taskTitle = document.createElement("strong");
      taskTitle.textContent = `${String(task.number).padStart(2, "0")} ${task.name}`;
      const dot = document.createElement("span");
      dot.className = `status-dot ${task.status}`;
      line.append(taskTitle, dot);

      const meta = document.createElement("div");
      meta.className = "meta";
      meta.append(
        badge(task.level, task.level),
        document.createTextNode(` · ${task.type} · ${formatStatus(task.status)}`)
      );

      li.append(line, meta);
      li.addEventListener("click", () => {
        window.dispatchEvent(new CustomEvent("goprep:open-task", { detail: { topic: task.topic, number: task.number } }));
      });
      els.taskList.appendChild(li);
    }
  }

  updateNavButtons(els);
}

export function updateNavButtons(els) {
  const prev = getAdjacentTask("prev");
  const next = getAdjacentTask("next");
  els.btnPrevTask.disabled = !prev || state.running;
  els.btnNextTask.disabled = !next || state.running;
}

let savedHideTimer = null;

const SAVE_LABELS = {
  idle: "",
  dirty: "Unsaved",
  saving: "Saving…",
  saved: "Saved",
  error: "Save failed",
};

export function setSaveIndicator(els, status) {
  clearTimeout(savedHideTimer);
  els.saveIndicator.className = `save-indicator ${status}`;
  els.saveIndicator.classList.toggle("hidden", status === "idle");
  els.saveIndicator.textContent = SAVE_LABELS[status] || "";

  if (status === "saved") {
    savedHideTimer = setTimeout(() => setSaveIndicator(els, "idle"), 2000);
  }
}

export function renderTaskHeader(els, task) {
  els.taskTitle.textContent = `${String(task.number).padStart(2, "0")} ${task.name}`;
  els.taskBadges.innerHTML = "";
  els.taskBadges.append(
    badge(task.topic),
    badge(task.level, task.level),
    badge(task.type),
    badge(formatStatus(task.status), task.status)
  );
  setSaveIndicator(els, "idle");

  if (task.hint) {
    els.btnHint.classList.remove("hidden");
    els.taskHint.textContent = task.hint;
  } else {
    els.btnHint.classList.add("hidden");
  }
  setHintOpen(els, false);
  setSolutionView(els, false);
  setTheoryView(els, false);

  els.btnReveal.classList.toggle("hidden", task.type !== "predict");
}

export function setTheoryView(els, on) {
  if (on) {
    els.solutionView.classList.add("hidden");
    els.btnSolution.classList.remove("active");
  }
  els.theoryView.classList.toggle("hidden", !on);
  els.btnTheory.classList.toggle("active", on);
  syncEditorVisibility(els);
}

export function setSolutionView(els, on, content = null) {
  if (on) {
    els.theoryView.classList.add("hidden");
    els.btnTheory.classList.remove("active");
    if (typeof content === "string") {
      setSolutionEditorContent(content);
    }
  }
  els.solutionView.classList.toggle("hidden", !on);
  els.btnSolution.classList.toggle("active", on);
  syncEditorVisibility(els);
  if (on) {
    layoutSolutionEditor();
  }
}

function syncEditorVisibility(els) {
  const showEditor =
    els.theoryView.classList.contains("hidden") &&
    els.solutionView.classList.contains("hidden");
  els.editorWorkspace.classList.toggle("hidden", !showEditor);
  if (state.editor && showEditor) {
    requestAnimationFrame(() => state.editor.layout());
  }
}

export function setHintOpen(els, open) {
  els.hintPanel.classList.toggle("hidden", !open);
  els.btnHint.classList.toggle("active", open);
}

export function setRunMenuOpen(els, open) {
  els.runMenu.classList.toggle("hidden", !open);
  els.btnRunMenu.setAttribute("aria-expanded", open ? "true" : "false");
}

export function initRunSplit(els) {
  els.btnRunMenu.addEventListener("click", (e) => {
    e.stopPropagation();
    const open = els.runMenu.classList.contains("hidden");
    setRunMenuOpen(els, open);
  });

  els.btnRunTopic.addEventListener("click", () => setRunMenuOpen(els, false));
  els.btnRunRace.addEventListener("click", () => setRunMenuOpen(els, false));

  document.addEventListener("click", (e) => {
    if (!els.runMenu.classList.contains("hidden") && !e.target.closest("#run-split")) {
      setRunMenuOpen(els, false);
    }
  });
}

export function initTaskViews(els) {
  els.btnTheory.addEventListener("click", () => {
    const on = els.theoryView.classList.contains("hidden");
    setTheoryView(els, on);
  });

  els.btnHint.addEventListener("click", () => {
    const open = els.hintPanel.classList.contains("hidden");
    setHintOpen(els, open);
  });

  els.btnHintClose.addEventListener("click", () => setHintOpen(els, false));

  els.btnSolutionClose.addEventListener("click", () => setSolutionView(els, false));
}

export function initSidebar(els) {
  els.btnSidebarToggle.addEventListener("click", () => {
    els.sidebar.classList.toggle("collapsed");
  });
}

export function initFilters(els, onChange) {
  document.querySelectorAll("[data-filter-level]").forEach((chip) => {
    chip.addEventListener("click", () => {
      document.querySelectorAll("[data-filter-level]").forEach((c) => c.classList.remove("active"));
      chip.classList.add("active");
      els.filterLevel.value = chip.dataset.filterLevel || "";
      onChange();
    });
  });

  els.btnFiltersMore.addEventListener("click", () => {
    const expanded = !els.filtersExtra.classList.contains("hidden");
    els.filtersExtra.classList.toggle("hidden", expanded);
    els.btnFiltersMore.setAttribute("aria-expanded", expanded ? "false" : "true");
    els.btnFiltersMore.textContent = expanded ? "More" : "Less";
  });
}

export function initSplitHandle(els) {
  const handle = els.splitHandle;
  const editorPanel = els.editorPanel;
  const outputPanel = els.outputPanel;
  let dragging = false;
  let startY = 0;
  let startEditorH = 0;

  handle.addEventListener("mousedown", (e) => {
    dragging = true;
    startY = e.clientY;
    startEditorH = editorPanel.offsetHeight;
    handle.classList.add("dragging");
    document.body.style.cursor = "row-resize";
    document.body.style.userSelect = "none";
    e.preventDefault();
  });

  document.addEventListener("mousemove", (e) => {
    if (!dragging) return;
    const delta = e.clientY - startY;
    const newH = Math.max(120, startEditorH + delta);
    editorPanel.style.flex = "none";
    editorPanel.style.height = `${newH}px`;
    outputPanel.style.flex = "1";
  });

  document.addEventListener("mouseup", () => {
    if (!dragging) return;
    dragging = false;
    handle.classList.remove("dragging");
    document.body.style.cursor = "";
    document.body.style.userSelect = "";
    if (state.editor) {
      state.editor.layout();
    }
  });
}

export function setEditorFullscreen(els, on) {
  document.body.classList.toggle("editor-fullscreen", on);
  els.iconFsEnter.classList.toggle("hidden", on);
  els.iconFsExit.classList.toggle("hidden", !on);
  els.btnEditorFs.title = on ? "Exit fullscreen (Esc)" : "Fullscreen editor (Esc)";
  els.btnEditorFs.setAttribute("aria-label", els.btnEditorFs.title);
  requestAnimationFrame(() => {
    if (state.editor) state.editor.layout();
  });
}

export function initEditorFullscreen(els) {
  els.btnEditorFs.addEventListener("click", () => {
    setEditorFullscreen(els, !document.body.classList.contains("editor-fullscreen"));
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && document.body.classList.contains("editor-fullscreen")) {
      setEditorFullscreen(els, false);
    }
  });
}

export function renderTheory(els, text) {
  if (!text || text.startsWith("No theory")) {
    els.theoryContent.textContent = text || "No theory file for this topic.";
    els.theoryContent.classList.add("muted");
    return;
  }
  renderMarkdown(text, els.theoryContent);
}

export function showWelcome(els) {
  els.welcome.classList.remove("hidden");
  els.taskDetail.classList.add("hidden");
}

export function showTaskDetail(els) {
  els.welcome.classList.add("hidden");
  els.taskDetail.classList.remove("hidden");
}

export function markTaskSaved(els) {
  markSaved();
  setSaveIndicator(els, "saved");
}
