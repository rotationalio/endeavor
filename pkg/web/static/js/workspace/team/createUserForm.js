import { formValidation } from "../../main.js";

const notyf = new Notyf({ duration: 5000, ripple: false });
const listRefreshDelayMs = 3000;

$(document).ready(() => formValidation("#createUserForm"));

let welcomeWarningShown = false;

function showWelcomeEmailWarning() {
  if (welcomeWarningShown) {
    return;
  }
  welcomeWarningShown = true;
  setTimeout(() => {
    welcomeWarningShown = false;
  }, 2000);

  notyf.error(
    "The user was added, but the welcome email could not be sent. Try inviting again later; contact support if the problem persists."
  );
}

function isCreateUserForm(elt) {
  return elt?.id === "createUserForm" || !!elt?.closest?.("#createUserForm");
}

// HTMX fires this from HX-Trigger when Quarterdeck reports a welcome-email failure.
document.body.addEventListener("invite-welcome-email-failed", (e) => {
  if (!isCreateUserForm(e.detail.elt)) {
    return;
  }
  showWelcomeEmailWarning();
});

function onCreateUserSuccess(e) {
  const xhr = e.detail.xhr;
  if (!xhr || xhr.status < 200 || xhr.status >= 300) {
    return;
  }

  notyf.success("User saved successfully; refreshing in 3 seconds.");

  const triggerHeader = xhr.getResponseHeader("HX-Trigger") || "";
  if (triggerHeader.includes("invite-welcome-email-failed")) {
    showWelcomeEmailWarning();
  }

  bootstrap.Modal.getInstance(document.getElementById("createUserModal"))?.hide();
  e.detail.elt.reset();

  const errEl = document.getElementById("createUserFormError");
  if (errEl) {
    errEl.innerHTML = "";
  }

  setTimeout(() => htmx.trigger(document.body, "user-created"), listRefreshDelayMs);
}

htmx.on("#createUserForm", "htmx:afterRequest", onCreateUserSuccess);
