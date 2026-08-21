export function api(path, options = {}) {
  return fetch(path, options).then(async (res) => {
    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      const err = new Error(body.error || res.statusText);
      if (body.line) err.line = body.line;
      if (body.column) err.column = body.column;
      if (body.detail) err.detail = body.detail;
      throw err;
    }
    const type = res.headers.get("content-type") || "";
    if (type.includes("application/json")) {
      return res.json();
    }
    return res.text();
  });
}

export async function streamNDJSON(path, body, onEvent) {
  const res = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });

  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    const err = new Error(body.error || res.statusText);
    if (body.line) err.line = body.line;
    if (body.column) err.column = body.column;
    if (body.detail) err.detail = body.detail;
    throw err;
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
      onEvent(JSON.parse(line));
    }
  }
}
