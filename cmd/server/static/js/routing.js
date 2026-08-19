import { state } from "./state.js";

const LEVEL_ORDER = { easy: 0, medium: 1, hard: 2 };

export function taskRoute(topic, number) {
  const num = String(number).padStart(2, "0");
  return `#/${topic}/${num}`;
}

export function parseRoute() {
  const hash = window.location.hash.slice(1);
  const match = hash.match(/^\/([^/]+)\/(\d+)$/);
  if (!match) return null;
  return { topic: match[1], number: parseInt(match[2], 10) };
}

export function navigateToTask(topic, number, replace = false) {
  const route = taskRoute(topic, number);
  if (replace) {
    history.replaceState({ topic, number }, "", route);
  } else {
    history.pushState({ topic, number }, "", route);
  }
}

export function clearRoute() {
  history.pushState(null, "", "#");
}

export function onRouteChange(callback) {
  window.addEventListener("popstate", () => {
    const route = parseRoute();
    callback(route);
  });
}

export function getFilteredTasks() {
  let tasks = state.tasks;
  const q = state.searchQuery.trim().toLowerCase();
  if (q) {
    tasks = tasks.filter((t) => {
      const hay = `${t.topic} ${t.name} ${String(t.number).padStart(2, "0")} ${t.level} ${t.type}`.toLowerCase();
      return hay.includes(q);
    });
  }
  return [...tasks].sort((a, b) => {
    if (a.topic !== b.topic) return a.topic.localeCompare(b.topic);
    const la = LEVEL_ORDER[a.level] ?? 99;
    const lb = LEVEL_ORDER[b.level] ?? 99;
    if (la !== lb) return la - lb;
    return a.number - b.number;
  });
}

export function getAdjacentTask(direction) {
  if (!state.current) return null;
  const tasks = getFilteredTasks();
  const idx = tasks.findIndex(
    (t) => t.topic === state.current.topic && t.number === state.current.number
  );
  if (idx < 0) return null;
  const next = direction === "next" ? idx + 1 : idx - 1;
  if (next < 0 || next >= tasks.length) return null;
  return tasks[next];
}
