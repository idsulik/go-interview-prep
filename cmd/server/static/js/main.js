import { state, resetOutput, isDirty } from "./state.js";
import { api, streamNDJSON } from "./api.js";
import {
  processOutputEvent,
  renderOutput,
  setOutputMode,
  appendOutputLive,
} from "./output.js";
import { initMonaco, initTheme, syncMonacoTheme } from "./monaco.js";
import {
  parseRoute,
  navigateToTask,
  onRouteChange,
  getAdjacentTask,
} from "./routing.js";
import {
  getElements,
  setSectionLoading,
  withSectionLoading,
  setStatus,
  setRunning,
  clearSectionLoading,
  renderProgress,
  populateTopicFilter,
  renderTaskList,
  renderTaskHeader,
  renderTheory,
  initRunSplit,
  initTaskViews,
  initSidebar,
  initFilters,
  initSplitHandle,
  initEditorFullscreen,
  confirmUnsaved,
  showWelcome,
  showTaskDetail,
  markTaskSaved,
  updateNavButtons,
  updateUnsavedBadge,
} from "./ui.js";

const els = getElements();

function showError(err) {
  setRunning(els, false);
  clearSectionLoading();
  setStatus(els, err.message, "error");
  if (!state.output.raw) {
    resetOutput();
  }
  state.output.message = { kind: "error", text: err.message };
  state.output.raw += `ERROR: ${err.message}\n`;
  renderOutput(els);
}

async function loadProgress() {
  return withSectionLoading("progress", "Loading progress…", async () => {
    const data = await api("/api/progress");
    renderProgress(els, data);
    return data;
  });
}

async function loadTasks() {
  return withSectionLoading("tasks", "Loading tasks…", async () => {
    const params = new URLSearchParams();
    if (els.filterTopic.value) params.set("topic", els.filterTopic.value);
    if (els.filterLevel.value) params.set("level", els.filterLevel.value);
    if (els.filterType.value) params.set("type", els.filterType.value);
    if (els.filterStatus.value) params.set("status", els.filterStatus.value);

    state.allTasks = await api(`/api/tasks?${params.toString()}`);
    state.tasks = state.allTasks;
    populateTopicFilter(els);
    renderTaskList(els);
  });
}

async function openTask(topic, number, { pushRoute = true, replaceRoute = false } = {}) {
  if (state.current && isDirty() && !confirmUnsaved()) {
    return;
  }

  showTaskDetail(els);
  setStatus(els, `Loading ${topic} #${number}…`, "busy");

  if (pushRoute) {
    navigateToTask(topic, number, replaceRoute);
  }

  await withSectionLoading("task", `Loading ${topic} #${number}…`, async () => {
    const task = await api(`/api/tasks/${topic}/${number}`);
    state.current = task;

    renderTaskHeader(els, task);

    if (state.editor) {
      state.editor.setValue(task.content);
      state.savedContent = task.content;
      syncMonacoTheme();
    }

    try {
      const theory = await api(`/api/theory/${topic}`);
      renderTheory(els, theory);
    } catch {
      renderTheory(els, "No theory file for this topic.");
    }

    resetOutput();
    renderOutput(els);
    renderTaskList(els);
  });

  setStatus(els, "Ready");
}

async function persistTask({ quiet = false } = {}) {
  if (!state.current || !state.editor) return;
  const put = () =>
    api(`/api/tasks/${state.current.topic}/${state.current.number}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ content: state.editor.getValue() }),
    });

  if (quiet) {
    await put();
  } else {
    setStatus(els, "Saving…", "busy");
    await withSectionLoading("task", "Saving…", put);
  }
  markTaskSaved(els);
  if (!quiet) {
    setStatus(els, "Saved", "ok");
    resetOutput();
    state.output.message = { kind: "ok", text: "Saved." };
    renderOutput(els);
  }
}

async function saveTask() {
  await persistTask();
}

async function saveIfDirty() {
  if (!isDirty()) return;
  await persistTask({ quiet: true });
}

async function runStream(path, body, label) {
  resetOutput();
  renderOutput(els);
  setRunning(els, true);
  setSectionLoading("output", true, label + "…");
  setStatus(els, label + "…", "busy");

  try {
    await streamNDJSON(path, { ...body, reveal: state.revealNext }, (event) => {
      processOutputEvent(event);
      appendOutputLive(els);
    });
    state.revealNext = false;

    if (state.output.done && !state.output.message && state.output.counts.fail === 0 && !state.output.packageOutput) {
      state.output.message = { kind: "ok", text: "All tests passed." };
    }
    renderOutput(els);
  } finally {
    setSectionLoading("output", false);
    setRunning(els, false);
  }
}

async function refreshTaskStatus() {
  if (!state.current) return;
  const refreshed = await api(`/api/tasks/${state.current.topic}/${state.current.number}`);
  state.current.status = refreshed.status;
  renderTaskHeader(els, { ...state.current, ...refreshed });
}

async function refreshProgress() {
  setSectionLoading("progress", true, "Checking progress…");
  try {
    await runStream("/api/progress/refresh", {}, "Checking progress");
    await loadProgress();
    await loadTasks();
    await refreshTaskStatus();
    setStatus(els, "Progress updated", "ok");
  } finally {
    setSectionLoading("progress", false);
  }
}

async function runTask() {
  if (!state.current) return;
  await saveIfDirty();
  await runStream(
    `/api/tasks/${state.current.topic}/${state.current.number}/test`,
    {},
    "Running task tests"
  );
  await loadProgress();
  await loadTasks();
  await refreshTaskStatus();
  setStatus(els, "Tests finished", state.output.counts.fail ? "error" : "ok");
}

async function runTopic(race = false) {
  if (!state.current) return;
  await saveIfDirty();
  const suffix = race ? "test-race" : "test";
  await runStream(
    `/api/topics/${state.current.topic}/${suffix}`,
    {},
    race ? "Running topic tests (race)" : "Running topic tests"
  );
  await loadProgress();
  await loadTasks();
  setStatus(els, "Tests finished", state.output.counts.fail ? "error" : "ok");
}

async function resetTask() {
  if (!state.current) return;
  const ok = window.confirm("Reset this task to the original stub? Your solution will be lost.");
  if (!ok) return;

  setStatus(els, "Resetting…", "busy");
  await withSectionLoading("task", "Resetting…", async () => {
    const res = await api(`/api/tasks/${state.current.topic}/${state.current.number}/reset`, {
      method: "POST",
    });
    if (state.editor && typeof res.content === "string") {
      state.editor.setValue(res.content);
    }
    markTaskSaved(els);
  });
  await loadProgress();
  await loadTasks();
  await refreshTaskStatus();
  resetOutput();
  state.output.message = { kind: "ok", text: "Task reset to the original stub." };
  renderOutput(els);
  setStatus(els, "Reset", "ok");
}

function navigateAdjacent(direction) {
  const task = getAdjacentTask(direction);
  if (task) {
    openTask(task.topic, task.number).catch(showError);
  }
}

function initKeyboard() {
  document.addEventListener("keydown", (e) => {
    const mod = e.metaKey || e.ctrlKey;
    if (!mod) return;

    if (e.key === "s") {
      e.preventDefault();
      if (state.current) saveTask().catch(showError);
    } else if (e.key === "Enter" && e.shiftKey) {
      e.preventDefault();
      if (state.current) runTopic(false).catch(showError);
    } else if (e.key === "Enter") {
      e.preventDefault();
      if (state.current) runTask().catch(showError);
    }
  });
}

function initEvents() {
  els.btnSave.addEventListener("click", () => saveTask().catch(showError));
  els.btnRunTask.addEventListener("click", () => runTask().catch(showError));
  els.btnRunTopic.addEventListener("click", () => runTopic(false).catch(showError));
  els.btnRunRace.addEventListener("click", () => runTopic(true).catch(showError));
  els.btnReset.addEventListener("click", () => resetTask().catch(showError));
  els.btnReveal.addEventListener("click", () => {
    state.revealNext = true;
    runTask().catch(showError);
  });
  els.btnRefreshProgress.addEventListener("click", () => refreshProgress().catch(showError));
  els.btnOutputFriendly.addEventListener("click", () => setOutputMode("friendly", els));
  els.btnOutputRaw.addEventListener("click", () => setOutputMode("raw", els));
  els.btnPrevTask.addEventListener("click", () => navigateAdjacent("prev"));
  els.btnNextTask.addEventListener("click", () => navigateAdjacent("next"));

  [els.filterTopic, els.filterType, els.filterStatus].forEach((el) => {
    el.addEventListener("change", () => loadTasks().catch(showError));
  });

  els.filterSearch.addEventListener("input", () => {
    state.searchQuery = els.filterSearch.value;
    renderTaskList(els);
  });

  window.addEventListener("goprep:open-task", (e) => {
    const { topic, number } = e.detail;
    openTask(topic, number).catch(showError);
  });

  onRouteChange((route) => {
    if (route) {
      openTask(route.topic, route.number, { pushRoute: false }).catch(showError);
    } else {
      if (isDirty() && !confirmUnsaved()) {
        const cur = state.current;
        if (cur) navigateToTask(cur.topic, cur.number, true);
        return;
      }
      state.current = null;
      showWelcome(els);
    }
  });

  window.addEventListener("beforeunload", (e) => {
    if (isDirty()) {
      e.preventDefault();
      e.returnValue = "";
    }
  });
}

async function boot() {
  initTheme(els);
  initTaskViews(els);
  initRunSplit(els);
  initSidebar(els);
  initFilters(els, () => loadTasks().catch(showError));
  initSplitHandle(els);
  initEditorFullscreen(els);
  initKeyboard();
  initEvents();

  initMonaco((editor) => {
    state.editor = editor;
    editor.onDidChangeModelContent(() => {
      updateUnsavedBadge(els);
    });

    if (state.current) {
      editor.setValue(state.current.content);
      state.savedContent = state.current.content;
      syncMonacoTheme();
    }
  });

  setStatus(els, "Loading…", "busy");

  try {
    await loadTasks();
    await loadProgress();
    setStatus(els, "Ready");
  } catch (err) {
    showError(err);
    return;
  }

  if (state.progressStale) {
    setStatus(els, "Ready — refresh progress to see solved/todo");
  }

  const route = parseRoute();
  if (route && !state.current) {
    await openTask(route.topic, route.number, { pushRoute: false });
  }
}

boot().catch(showError);
