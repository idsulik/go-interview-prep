import { state, escapeHTML, formatElapsed, createOutputState } from "./state.js";

export function processOutputEvent(event) {
  const out = state.output;
  const action = event.Action || "";
  const test = event.Test || "";
  const text = event.Output || "";

  if (action === "done") {
    out.done = true;
    finalizeIncompleteTests(out);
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
    if (action === "pass") out.packageStatus = "pass";
    else if (action === "fail") out.packageStatus = "fail";
    if (text && (action === "output" || action === "fail")) {
      out.packageOutput += text;
      if (looksLikeCrash(text)) {
        const target = deepestRunningTest(out);
        if (target) {
          target.output += text;
          markTestFailed(out, target);
        }
      }
    }
    return;
  }

  let entry = out.tests.get(test);
  if (!entry) {
    entry = { name: test, status: "running", output: "", elapsed: 0 };
    out.tests.set(test, entry);
  }

  if (text) entry.output += text;

  if (action === "pass") {
    entry.status = "pass";
    entry.elapsed = event.Elapsed || entry.elapsed;
    out.counts.pass += 1;
    out.totalElapsed += entry.elapsed;
  } else if (action === "fail") {
    markTestFailed(out, entry, event.Elapsed);
  } else if (action === "skip") {
    entry.status = "skip";
    entry.elapsed = event.Elapsed || entry.elapsed;
    out.counts.skip += 1;
    out.totalElapsed += entry.elapsed;
  } else if (looksLikeCrash(text)) {
    markTestFailed(out, entry);
  }
}

function looksLikeCrash(text) {
  return /^\s*panic: /m.test(text) || /^\s*fatal error: /m.test(text);
}

function deepestRunningTest(out) {
  let best = null;
  for (const entry of out.tests.values()) {
    if (entry.status !== "running") continue;
    if (!best || entry.name.length > best.name.length) best = entry;
  }
  return best;
}

function markTestFailed(out, entry, elapsed) {
  if (elapsed) entry.elapsed = elapsed;
  if (entry.status === "fail") return;
  if (entry.status === "pass") {
    out.counts.pass = Math.max(0, out.counts.pass - 1);
  } else if (entry.status === "skip") {
    out.counts.skip = Math.max(0, out.counts.skip - 1);
  }
  entry.status = "fail";
  out.counts.fail += 1;
  if (entry.elapsed) out.totalElapsed += entry.elapsed;
}

function hasChildTest(out, name) {
  const prefix = name + "/";
  for (const other of out.tests.keys()) {
    if (other.startsWith(prefix)) return true;
  }
  return false;
}

function finalizeIncompleteTests(out) {
  for (const entry of out.tests.values()) {
    if (entry.status !== "running") continue;
    if (hasChildTest(out, entry.name)) continue;
    markTestFailed(out, entry);
  }
}

function appendRaw(text) {
  state.output.raw += text;
}

function friendlyFailureLines(output) {
  return output
    .split("\n")
    .map((line) => line.trimEnd())
    .filter((line) => line.trim())
    .map((line) => line.replace(/^\t+/, ""));
}

function isPackageResultLine(line) {
  return line === "PASS" || line === "FAIL" || /^ok\s+\S+/.test(line) || /^FAIL\s+\S+/.test(line);
}

function shouldShowPackageOutput(out) {
  const text = out.packageOutput.trim();
  if (!text) return false;
  const lines = text.split("\n").map((l) => l.trim()).filter(Boolean);
  const testsHaveCrash = [...out.tests.values()].some((t) => looksLikeCrash(t.output));
  if (testsHaveCrash || (out.counts.fail > 0 && lines.every(isPackageResultLine))) {
    return false;
  }
  if (out.packageStatus === "fail" || out.counts.fail > 0) return true;
  return !lines.every((line) => line === "PASS" || /^ok\s+\S+/.test(line));
}

export function renderFriendlyOutput(els) {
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
  const failed = tests.filter(
    (t) => t.status === "fail" && !tests.some((c) => c.status === "fail" && c.name.startsWith(t.name + "/"))
  );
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

export function renderOutput(els) {
  if (state.outputMode === "raw") {
    els.testOutputFriendly.classList.add("hidden");
    els.testOutputRaw.classList.remove("hidden");
    els.testOutputRaw.textContent = state.output.raw || "Run a task to see output here.";
    els.testOutputRaw.classList.toggle("muted", !state.output.raw);
    if (state.output.raw) {
      els.testOutputRaw.scrollTop = els.testOutputRaw.scrollHeight;
    }
  } else {
    els.testOutputRaw.classList.add("hidden");
    els.testOutputFriendly.classList.remove("hidden");
    renderFriendlyOutput(els);
  }
  syncOutputVisibility(els);
}

export function setOutputMode(mode, els) {
  state.outputMode = mode;
  els.btnOutputFriendly.classList.toggle("active", mode === "friendly");
  els.btnOutputRaw.classList.toggle("active", mode === "raw");
  renderOutput(els);
}

export function appendOutputLive(els) {
  syncOutputVisibility(els, true);
  if (state.outputMode === "friendly") {
    renderFriendlyOutput(els);
  } else {
    els.testOutputRaw.textContent = state.output.raw;
    els.testOutputRaw.scrollTop = els.testOutputRaw.scrollHeight;
  }
}

function hasOutputContent() {
  const out = state.output;
  if (!out) return false;
  if (out.message) return true;
  if (out.raw && out.raw.trim()) return true;
  if (out.tests && out.tests.size > 0) return true;
  if (out.packageOutput && out.packageOutput.trim()) return true;
  return false;
}

export function syncOutputVisibility(els, forceShow = false) {
  if (!els.outputPanel) return;
  const outputBody = document.querySelector('[data-section="output"]');
  const running = outputBody?.classList.contains("is-loading");
  const show = forceShow || running || hasOutputContent();
  els.outputPanel.classList.toggle("hidden", !show);
  if (els.splitHandle) {
    els.splitHandle.classList.toggle("hidden", !show);
  }
  if (!show && els.editorPanel) {
    els.editorPanel.style.height = "";
    els.editorPanel.style.flex = "1";
  }
  if (state.editor) {
    requestAnimationFrame(() => state.editor.layout());
  }
}
