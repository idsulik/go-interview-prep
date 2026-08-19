export function renderMarkdown(text, container) {
  if (typeof marked !== "undefined" && marked.parse) {
    container.innerHTML = marked.parse(text);
    container.classList.remove("muted");
  } else {
    container.textContent = text;
  }
}

export function renderPlainText(text, container) {
  container.textContent = text;
}
