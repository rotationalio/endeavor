// Toggle rich/raw LLM output display.
export function toggleOutput(toggleBtn) {
  const root = toggleBtn.closest(".llm-output");
  if (!root) return;

  const richOutput = root.querySelector(".output-rich");
  const rawOutput = root.querySelector(".output-raw");
  if (!richOutput || !rawOutput) return;

  const showingRaw = !rawOutput.classList.contains("d-none");
  richOutput.classList.toggle("d-none", !showingRaw);
  rawOutput.classList.toggle("d-none", showingRaw);
  toggleBtn.textContent = showingRaw ? "Show Raw" : "Show Rich";
}

document.body.addEventListener("click", (event) => {
  const toggleBtn = event.target.closest(".toggle-output-btn");
  if (toggleBtn) {
    toggleOutput(toggleBtn);
  }
});
