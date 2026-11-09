import { clearFormErrors } from "../../main.js";
import "../../utils/output.js";
import { resetMediaDropzone } from "../../workspace/media/index.js";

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

// Find the output panel for a test form via its hx-target. The panel sits outside
// the form, so we cannot use closest() from the form itself.
function testOutputPanel(form) {
  const target = form.getAttribute("hx-target");
  return target ? document.querySelector(target)?.closest(".test-output-panel") : null;
}

// Clear the input context and hide previous output results.
function clearTestForm(form) {
  const textarea = document.getElementById(form.dataset.input);
  if (textarea) {
    textarea.value = "";
  }

  // Drop any selected attachments and restore the dropzone prompt.
  resetMediaDropzone(form);

  const panel = testOutputPanel(form);
  if (panel) {
    panel.querySelector(".test-output-placeholder")?.classList.remove("d-none");
    const results = panel.querySelector(".test-output-results");
    if (results) {
      results.innerHTML = "";
      results.classList.add("d-none");
    }
  }

  form.querySelector(".clear-test-input-btn")?.classList.add("d-none");
  clearFormErrors(form);
}

document.body.addEventListener("click", (event) => {
  // Clear is shared by the sandbox and the test deployment modal.
  const clearBtn = event.target.closest(".clear-test-input-btn");
  if (!clearBtn) return;

  const form = clearBtn.closest("form.test-release-form");
  if (form) {
    clearTestForm(form);
  }
});

// After a successful test request, show the Clear button and swap the placeholder
// for the results panel.
document.body.addEventListener("htmx:afterRequest", (event) => {
  const form = event.detail?.elt;
  if (!form?.classList?.contains("test-release-form") || event.detail.failed) {
    return;
  }

  form.querySelector(".clear-test-input-btn")?.classList.remove("d-none");

  const panel = testOutputPanel(form);
  if (!panel) return;
  panel.querySelector(".test-output-placeholder")?.classList.add("d-none");
  panel.querySelector(".test-output-results")?.classList.remove("d-none");
});
