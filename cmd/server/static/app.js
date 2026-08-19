const state = {
  tasks: [],
  current: null,
  editor: null,
  revealNext: false,
  running: false,
  progressStale: true,
  outputMode: "friendly",
  output: createOutputState(),
};

const els = {
  statusBar: document.getElementById("status-bar"),
  progressSummary: document.getElementById("progress-summary"),
  taskList: document.getElementById("task-list"),
  welcome: document.getElementById("welcome"),
  taskDetail: document.getElementById("task-detail"),
  taskTitle: document.getElementById("task-title"),
  taskBadges: document.getElementById("task-badges"),
  taskDescription: document.getElementById("task-description"),
  taskHint: document.getElementById("task-hint"),
  hintBlock: document.getElementById("hint-block"),
  theoryContent: document.getElementById("theory-content"),
  testOutputFriendly: document.getElementById("test-output-friendly"),
  testOutputRaw: document.getElementById("test-output-raw"),
  filterTopic: document.getElementById("filter-topic"),
  filterLevel: document.getElementById("filter-level"),
  filterType: document.getElementById("filter-type"),
  filterStatus: document.getElementById("filter-status"),
  btnSave: document.getElementById("btn-save"),
  btnRunTask: document.getElementById("btn-run-task"),
  btnRunTopic: document.getElementById("btn-run-topic"),
  btnRunRace: document.getElementById("btn-run-race"),
  btnReveal: document.getElementById("btn-reveal"),
  btnRefreshProgress: document.getElementById("btn-refresh-progress"),
  btnOutputFriendly: document.getElementById("btn-output-friendly"),
  btnOutputRaw: document.getElementById("btn-output-raw"),
};

const sectionLoading = {};

function setSectionLoading(section, loading, label = "Loading…") {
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
}

async function withSectionLoading(section, label, fn) {
  setSectionLoading(section, true, label);
  try {
    return await fn();
  } finally {
    setSectionLoading(section, false);
  }
}

function createOutputState() {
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

function resetOutput(message = null) {
  state.output = createOutputState();
  if (message) {
    state.output.message = { kind: "info", text: message };
  }
  renderOutput();
}

function processOutputEvent(event) {
  const out = state.output;
  const action = event.Action || "";
  const test = event.Test || "";
  const text = event.Output || "";

  if (action === "done") {
    out.done = true;
    appendRaw("\n--- done ---\n");
    return;
  }

  if (action === "error") {
    out.message = { kind: "error", text: text || "Test run failed" };
    appendRaw(`ERROR: ${text}\n`);
    return;
  }

  if (text) {
    appendRaw(text);
  } else if (test && action && action !== "output") {
    appendRaw(`${action.toUpperCase()} ${test}\n`);
  }

  if (!test) {
    if (action === "pass") {
      out.packageStatus = "pass";
    } else if (action === "fail") {
      out.packageStatus = "fail";
    }
    if (text && (action === "output" || action === "fail")) {
      out.packageOutput += text;
    }
    return;
  }

  let entry = out.tests.get(test);
  if (!entry) {
    entry = { name: test, status: "running", output: "", elapsed: 0 };
    out.tests.set(test, entry);
  }

  if (text) {
    entry.output += text;
  }

  if (action === "pass") {
    entry.status = "pass";
    entry.elapsed = event.Elapsed || entry.elapsed;
    out.counts.pass += 1;
    out.totalElapsed += entry.elapsed;
  } else if (action === "fail") {
    entry.status = "fail";
    entry.elapsed = event.Elapsed || entry.elapsed;
    out.counts.fail += 1;
    out.totalElapsed += entry.elapsed;
  } else if (action === "skip") {
    entry.status = "skip";
    entry.elapsed = event.Elapsed || entry.elapsed;
    out.counts.skip += 1;
    out.totalElapsed += entry.elapsed;
  }
}

function appendRaw(text) {
  state.output.raw += text;
  if (state.outputMode === "raw") {
    els.testOutputRaw.textContent = state.output.raw;
    els.testOutputRaw.scrollTop = els.testOutputRaw.scrollHeight;
  }
}

function formatElapsed(seconds) {
  if (!seconds || seconds < 0.001) return "";
  if (seconds < 1) return `${Math.round(seconds * 1000)}ms`;
  return `${seconds.toFixed(2)}s`;
}

function escapeHTML(text) {
  return text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

function friendlyFailureLines(output) {
  return output
    .split("\n")
    .map((line) => line.trimEnd())
    .filter((line) => line.trim())
  .map((line) => line.replace(/^\t+/, ""));
}

function shouldShowPackageOutput(out) {
  const text = out.packageOutput.trim();
  if (!text) return false;
  if (out.packageStatus === "fail" || out.counts.fail > 0) return true;
  // Hide routine go test footer lines (PASS / ok pkg 1.2s) in Summary view.
  const lines = text.split("\n").map((l) => l.trim()).filter(Boolean);
  return !lines.every((line) => line === "PASS" || /^ok\s+\S+/.test(line));
}

function renderFriendlyOutput() {
  const out = state.output;
  const parts = [];

  if (out.message) {
    const cls = out.message.kind === "error" ? "error" : out.message.kind === "ok" ? "ok" : "info";
    parts.push(`<div class="output-message ${cls}">${escapeHTML(out.message.text)}</div>`);
  }

  const hasResults = out.tests.size > 0 || out.packageOutput;
  if (hasResults) {
    const summaryBits = [];
    if (out.counts.pass) summaryBits.push(`<span class="count-pass">${out.counts.pass} passed</span>`);
    if (out.counts.fail) summaryBits.push(`<span class="count-fail">${out.counts.fail} failed</span>`);
    if (out.counts.skip) summaryBits.push(`<span class="count-skip">${out.counts.skip} skipped</span>`);
    const elapsed = formatElapsed(out.totalElapsed);
    if (elapsed) summaryBits.push(`<span class="count-skip">${elapsed}</span>`);
    if (summaryBits.length) {
      parts.push(`<div class="output-summary">${summaryBits.join(" · ")}</div>`);
    }
  }

  if (shouldShowPackageOutput(out)) {
    const cls = out.packageStatus === "fail" || out.counts.fail > 0 ? "error" : "info";
    parts.push(`<div class="output-message ${cls}">${escapeHTML(out.packageOutput.trim())}</div>`);
  }

  const tests = [...out.tests.values()].sort((a, b) => a.name.localeCompare(b.name));
  const failed = tests.filter((t) => t.status === "fail");
  const passed = tests.filter((t) => t.status === "pass" && !t.name.includes("/"));
  const skipped = tests.filter((t) => t.status === "skip");

  const renderResult = (t) => {
    const icon = t.status === "pass" ? "✓" : t.status === "fail" ? "✗" : t.status === "skip" ? "−" : "…";
    const time = formatElapsed(t.elapsed);
    const body =
      t.status === "fail" && t.output.trim()
        ? `<div class="output-result-body">${escapeHTML(friendlyFailureLines(t.output).join("\n"))}</div>`
        : "";
    return `
      <li class="output-result">
        <div class="output-result-header ${t.status}">
          <span class="result-icon">${icon}</span>
          <span class="result-name">${escapeHTML(t.name)}</span>
          ${time ? `<span class="result-time">${time}</span>` : ""}
        </div>
        ${body}
      </li>`;
  };

  if (failed.length || passed.length || skipped.length) {
    const sections = [];
    if (failed.length) {
      sections.push(`<p class="muted small">Failed</p><ul class="output-results">${failed.map(renderResult).join("")}</ul>`);
    }
    if (passed.length) {
      sections.push(`<p class="muted small">Passed</p><ul class="output-results">${passed.map(renderResult).join("")}</ul>`);
    }
    if (skipped.length) {
      sections.push(`<p class="muted small">Skipped</p><ul class="output-results">${skipped.map(renderResult).join("")}</ul>`);
    }
    parts.push(sections.join(""));
  }

  if (!parts.length) {
    els.testOutputFriendly.innerHTML = "<p class='placeholder'>Run a task to see results here.</p>";
    els.testOutputFriendly.classList.add("muted");
    return;
  }

  els.testOutputFriendly.classList.remove("muted");
  els.testOutputFriendly.innerHTML = parts.join("");
  els.testOutputFriendly.scrollTop = els.testOutputFriendly.scrollHeight;
}

function renderOutput() {
  if (state.outputMode === "raw") {
    els.testOutputFriendly.classList.add("hidden");
    els.testOutputRaw.classList.remove("hidden");
    els.testOutputRaw.textContent = state.output.raw || "Run a task to see output here.";
    els.testOutputRaw.classList.toggle("muted", !state.output.raw);
  } else {
    els.testOutputRaw.classList.add("hidden");
    els.testOutputFriendly.classList.remove("hidden");
    renderFriendlyOutput();
  }
}

function setOutputMode(mode) {
  state.outputMode = mode;
  els.btnOutputFriendly.classList.toggle("active", mode === "friendly");
  els.btnOutputRaw.classList.toggle("active", mode === "raw");
  renderOutput();
}

function setStatus(text, kind = "") {
  els.statusBar.textContent = text;
  els.statusBar.className = "status-bar" + (kind ? ` ${kind}` : "");
}

function setRunning(running) {
  state.running = running;
  const disabled = running;
  els.btnSave.disabled = disabled;
  els.btnRunTask.disabled = disabled;
  els.btnRunTopic.disabled = disabled;
  els.btnRunRace.disabled = disabled;
  els.btnReveal.disabled = disabled;
  els.btnRefreshProgress.disabled = disabled;
}

function api(path, options = {}) {
  return fetch(path, options).then(async (res) => {
    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      throw new Error(body.error || res.statusText);
    }
    const type = res.headers.get("content-type") || "";
    if (type.includes("application/json")) {
      return res.json();
    }
    return res.text();
  });
}

function badge(text, className = "") {
  const span = document.createElement("span");
  span.className = `badge ${className}`.trim();
  span.textContent = text;
  return span;
}

function formatStatus(status) {
  if (status === "unknown") return "not checked";
  return status;
}

function renderProgress(data) {
  state.progressStale = data.stale;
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
    ? "<p class='muted small'>Not checked yet. Click <strong>Refresh</strong> to run all tests (1–2 min).</p>"
    : `<p class='muted small'>Updated ${data.updated_at ? new Date(data.updated_at).toLocaleString() : "recently"}</p>`;

  els.progressSummary.innerHTML = `
    ${meta}
    <table>
      <thead>
        <tr><th>Topic</th><th>Solved</th><th>Easy</th><th>Medium</th><th>Hard</th></tr>
      </thead>
      <tbody>
        ${rows}
        <tr><td><strong>TOTAL</strong></td><td>${data.total.solved}/${data.total.total}</td><td>${totalLevels}</td></tr>
      </tbody>
    </table>`;
}

function populateTopicFilter() {
  const topics = [...new Set(state.tasks.map((t) => t.topic))].sort();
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

function renderTaskList() {
  els.taskList.innerHTML = "";
  if (state.tasks.length === 0) {
    els.taskList.innerHTML = "<li class='muted'>No tasks match filters.</li>";
    return;
  }
  state.tasks.forEach((task) => {
    const li = document.createElement("li");
    if (state.current && state.current.topic === task.topic && state.current.number === task.number) {
      li.classList.add("active");
    }
    li.innerHTML = `
      <div class="task-line">
        <strong>${String(task.number).padStart(2, "0")} ${task.name}</strong>
        <span class="status-dot ${task.status}"></span>
      </div>
      <div class="meta">${task.topic} · ${task.level} · ${task.type} · ${formatStatus(task.status)}</div>`;
    li.addEventListener("click", () => openTask(task.topic, task.number));
    els.taskList.appendChild(li);
  });
}

async function loadProgress() {
  return withSectionLoading("progress", "Loading progress…", async () => {
    const data = await api("/api/progress");
    renderProgress(data);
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

    state.tasks = await api(`/api/tasks?${params.toString()}`);
    populateTopicFilter();
    renderTaskList();
  });
}

async function openTask(topic, number) {
  els.welcome.classList.add("hidden");
  els.taskDetail.classList.remove("hidden");
  setStatus(`Loading ${topic} #${number}…`, "busy");

  await withSectionLoading("task", `Loading ${topic} #${number}…`, async () => {
    const task = await api(`/api/tasks/${topic}/${number}`);
    state.current = task;

    els.taskTitle.textContent = `${String(task.number).padStart(2, "0")} ${task.name}`;
    els.taskBadges.innerHTML = "";
    els.taskBadges.append(
      badge(task.topic),
      badge(task.level),
      badge(task.type),
      badge(formatStatus(task.status), task.status)
    );
    els.taskDescription.textContent = task.description || "";

    if (task.hint) {
      els.hintBlock.classList.remove("hidden");
      els.taskHint.textContent = task.hint;
    } else {
      els.hintBlock.classList.add("hidden");
    }

    if (state.editor) {
      state.editor.setValue(task.content);
    }

    try {
      const theory = await api(`/api/theory/${topic}`);
      els.theoryContent.textContent = theory;
    } catch {
      els.theoryContent.textContent = "No theory file for this topic.";
    }

    renderTaskList();
  });

  setStatus("Ready");
}

async function saveTask() {
  if (!state.current || !state.editor) return;
  setStatus("Saving…", "busy");
  await withSectionLoading("task", "Saving…", async () => {
    await api(`/api/tasks/${state.current.topic}/${state.current.number}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ content: state.editor.getValue() }),
    });
  });
  setStatus("Saved", "ok");
  resetOutput();
  state.output.message = { kind: "ok", text: "Saved." };
  renderOutput();
}

function appendOutput(text) {
  appendRaw(text);
  renderFriendlyOutput();
}

async function streamNDJSON(path, body = {}, label = "Running tests") {
  resetOutput();
  setRunning(true);
  setSectionLoading("output", true, label + "…");
  setStatus(label + "…", "busy");

  try {
    const res = await fetch(path, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ ...body, reveal: state.revealNext }),
    });
    state.revealNext = false;

    if (!res.ok) {
      const err = await res.json().catch(() => ({}));
      throw new Error(err.error || res.statusText);
    }

    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buffer = "";

    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split("\n");
      buffer = lines.pop() || "";
      for (const line of lines) {
        if (!line.trim()) continue;
        const event = JSON.parse(line);
        processOutputEvent(event);
        if (state.outputMode === "friendly") {
          renderFriendlyOutput();
        }
      }
    }

    if (state.output.done && !state.output.message && state.output.counts.fail === 0 && !state.output.packageOutput) {
      state.output.message = { kind: "ok", text: "All tests passed." };
    }
    renderOutput();
  } finally {
    setSectionLoading("output", false);
    setRunning(false);
  }
}

async function refreshProgress() {
  setSectionLoading("progress", true, "Checking progress…");
  try {
    await streamNDJSON("/api/progress/refresh", {}, "Checking progress");
    await loadProgress();
    await loadTasks();
    if (state.current) {
      const refreshed = await api(`/api/tasks/${state.current.topic}/${state.current.number}`);
      state.current.status = refreshed.status;
      els.taskBadges.innerHTML = "";
      els.taskBadges.append(
        badge(refreshed.topic),
        badge(refreshed.level),
        badge(refreshed.type),
        badge(formatStatus(refreshed.status), refreshed.status)
      );
    }
    setStatus("Progress updated", "ok");
  } finally {
    setSectionLoading("progress", false);
  }
}

async function runTask() {
  if (!state.current) return;
  await streamNDJSON(
    `/api/tasks/${state.current.topic}/${state.current.number}/test`,
    {},
    "Running task tests"
  );
  await loadProgress();
  await loadTasks();
  if (state.current) {
    const refreshed = await api(`/api/tasks/${state.current.topic}/${state.current.number}`);
    state.current.status = refreshed.status;
    els.taskBadges.querySelectorAll(".badge").forEach((b, i) => {
      if (i === 3) {
        b.textContent = formatStatus(refreshed.status);
        b.className = `badge ${refreshed.status}`;
      }
    });
  }
  setStatus("Tests finished", "ok");
}

async function runTopic(race = false) {
  if (!state.current) return;
  const suffix = race ? "test-race" : "test";
  await streamNDJSON(
    `/api/topics/${state.current.topic}/${suffix}`,
    {},
    race ? "Running topic tests (race)" : "Running topic tests"
  );
  await loadProgress();
  await loadTasks();
  setStatus("Tests finished", "ok");
}

function initMonaco() {
  require.config({
    paths: { vs: "https://cdn.jsdelivr.net/npm/monaco-editor@0.52.2/min/vs" },
  });
  require(["vs/editor/editor.main"], () => {
    state.editor = monaco.editor.create(document.getElementById("editor"), {
      value: "",
      language: "go",
      theme: "vs-dark",
      automaticLayout: true,
      minimap: { enabled: false },
      fontSize: 14,
    });
  });
}

function clearSectionLoading() {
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

function showError(err) {
  setRunning(false);
  clearSectionLoading();
  setStatus(err.message, "error");
  if (!state.output.raw) {
    resetOutput();
  }
  state.output.message = { kind: "error", text: err.message };
  appendRaw(`ERROR: ${err.message}\n`);
  renderOutput();
}

els.btnSave.addEventListener("click", () => saveTask().catch(showError));
els.btnRunTask.addEventListener("click", () => runTask().catch(showError));
els.btnRunTopic.addEventListener("click", () => runTopic(false).catch(showError));
els.btnRunRace.addEventListener("click", () => runTopic(true).catch(showError));
els.btnReveal.addEventListener("click", () => {
  state.revealNext = true;
  runTask().catch(showError);
});
els.btnRefreshProgress.addEventListener("click", () => refreshProgress().catch(showError));
els.btnOutputFriendly.addEventListener("click", () => setOutputMode("friendly"));
els.btnOutputRaw.addEventListener("click", () => setOutputMode("raw"));

[els.filterTopic, els.filterLevel, els.filterType, els.filterStatus].forEach((el) => {
  el.addEventListener("change", () => loadTasks().catch(showError));
});

async function boot() {
  initMonaco();
  setStatus("Loading…", "busy");

  try {
    await loadTasks();
    await loadProgress();
    setStatus("Ready");
  } catch (err) {
    showError(err);
    return;
  }

  if (state.progressStale) {
    setStatus("Ready — refresh progress to see solved/todo");
  }
}

boot().catch(showError);
