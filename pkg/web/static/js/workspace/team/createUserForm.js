import { formValidation, notyf } from "../../../js/main.js";

const createUserFormID = "#createUserForm";

// hxTriggerEvents parses an HX-Trigger response header (plain name or JSON object).
function hxTriggerEvents(header) {
  if (!header) {
    return new Set();
  }
  const trimmed = header.trim();
  if (trimmed.startsWith("{")) {
    try {
      return new Set(Object.keys(JSON.parse(trimmed)));
    } catch {
      return new Set();
    }
  }
  return new Set([trimmed]);
}

$(document).ready(function () {
  formValidation(createUserFormID);
});

document.body.addEventListener("htmx:afterRequest", (e) => {
  const { target, successful, requestConfig, xhr } = e.detail;
  if (requestConfig.verb !== "post" || target.id !== "createUserForm" || !successful) {
    return;
  }

  const triggerHeader = xhr.getResponseHeader("HX-Trigger");
  const triggers = hxTriggerEvents(triggerHeader);

  // Refresh the team list even when Quarterdeck skips the welcome email (verified user).
  htmx.trigger(document.body, "user-created");

  notyf.success("User saved successfully.");

  if (triggers.has("invite-welcome-email-failed")) {
    notyf.open({
      type: "warning",
      message:
        "The user was added, but the welcome email could not be sent. Check logs or try inviting again later.",
      duration: 8000,
    });
  }

  const createUserModal = bootstrap.Modal.getInstance(document.getElementById("createUserModal"));
  createUserModal?.hide();
  target.reset();

  const errEl = document.getElementById("createUserFormError");
  if (errEl) {
    errEl.innerHTML = "";
  }
});
