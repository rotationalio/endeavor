import { clearFormErrors } from "../../main.js";

export function initializeReleaseModalEvents() {
  document.body.addEventListener("release-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete release modal.
    if (elt?.id === "deleteButton") {
      bootstrap.Modal.getInstance(document.getElementById("deleteModal"))?.hide();
    }
  });

  document.body.addEventListener("release-created", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "deployTaskForm") {
      return;
    }

    // Close the deploy modal after the releases have been created.
    bootstrap.Modal.getInstance(document.getElementById("deployTaskModal"))?.hide();
    elt.reset();
    clearFormErrors(elt);
  });
}

function toggleOutput() {
  const richOutput = document.getElementById("outputRich");
  const rawOutput = document.getElementById("outputRaw");
  const toggleBtn = document.getElementById("toggleOutputBtn");

  console.log(richOutput, rawOutput, toggleBtn);

  if (!richOutput || !rawOutput || !toggleBtn) return;

  const showingRaw = !rawOutput.classList.contains("d-none");
  richOutput.classList.toggle("d-none", !showingRaw);
  rawOutput.classList.toggle("d-none", showingRaw);
  toggleBtn.textContent = showingRaw ? "Show Raw" : "Show Rich";
}

document.body.addEventListener("click", (event) => {
  if (event.target.closest("#toggleOutputBtn")) {
    toggleOutput();
  }
});