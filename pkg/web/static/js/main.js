import { initializeAgentModalEvents } from "./events/agents.js";
import { initializeExperimentModalEvents } from "./events/experiments.js";
import { initializeLLMModalEvents } from "./events/llms.js";
import { initializeMetricModalEvents } from "./events/metrics.js";
import { initializeReviewModalEvents } from "./events/reviews.js";
import { initializeTaskModalEvents } from "./studio/tasks/tasks.js";
import { initializeTestCaseModalEvents } from "./events/testCases.js";
import { initializeToolModalEvents } from "./events/tools.js";
import { initializeCatalogRuleEvents } from "./events/workspace/catalogRules.js";
import { initializeMediaModalEvents } from "./events/workspace/media.js";
import {
  initializeProviderCredentialModalEvents,
  initializeProviderEvents,
} from "./events/workspace/providers.js";
import { bindTruncateToggles } from "./utils/text.js";

// Initialize and set Notyf config to display toast notifications.
export const notyf = new Notyf({
  duration: 5000,
  ripple: false,
});

const csrfErrorHeaders = [
  document.querySelector('meta[name="endeavor-csrf-error-header"]')?.content,
  document.querySelector('meta[name="quarterdeck-csrf-error-header"]')?.content,
].filter(Boolean);

// Shows a CSRF-specific toast only when the response carries a configured rejection header.
function showCSRFErrorToast(xhr) {
  if (xhr?.status !== 403) {
    return false;
  }

  const rejected = csrfErrorHeaders.some(
    (header) => xhr.getResponseHeader(header) === "csrf_request_rejected",
  );
  if (!rejected) {
    return false;
  }

  notyf.error(
    "Request blocked by CSRF protection. Please fully reload the page. Contact support if it still fails.",
  );
  return true;
}

// Prepares marked HTMX requests to receive binary download responses.
function configureFileDownload(event) {
  if (event.detail.elt?.hasAttribute("data-file-download")) {
    event.detail.xhr.responseType = "blob";
  }
}

// Converts marked binary HTMX responses into browser downloads instead of page swaps.
function handleFileDownloadSwap(event) {
  if (!event.detail.elt?.hasAttribute("data-file-download")) {
    return;
  }

  const response = event.detail.xhr;
  if (!(response?.response instanceof Blob)) {
    return;
  }

  const filename =
    response
      .getResponseHeader("Content-Disposition")
      ?.split("filename=")[1]
      ?.replaceAll('"', "")
      .trim() || "download";
  const download = document.createElement("a");
  download.href = URL.createObjectURL(response.response);
  download.download = filename;
  download.click();
  URL.revokeObjectURL(download.href);
  event.preventDefault();
}

document.body.addEventListener("htmx:beforeRequest", configureFileDownload);
document.body.addEventListener("htmx:beforeSwap", handleFileDownloadSwap);

function isDeleteConfirmation(detail) {
  return detail.requestConfig?.verb === "delete" &&
    detail.elt?.matches?.("#deleteModal #deleteButton");
}

function initializeDeleteModal() {
  const modal = document.getElementById("deleteModal");
  if (!modal) return;

  modal.addEventListener("htmx:afterRequest", ({ detail }) => {
    if (!isDeleteConfirmation(detail)) return;

    if (!detail.successful) {
      // HTTP errors are handled by htmx:responseError.
      if (detail.xhr.status === 0) {
        notyf.error("Could not confirm deletion. Check your connection.");
      }
      return;
    }

    bootstrap.Modal.getInstance(modal)?.hide();
  });
}

// Handles configured CSRF rejections first, then preserves the existing route and API error behavior.
document.body.addEventListener("htmx:responseError", (e) => {
  if (e.defaultPrevented) {
    return;
  }

  if (showCSRFErrorToast(e.detail.xhr)) {
    e.preventDefault();
    return;
  }

  const status = e.detail.xhr.status;
  if ((status === 500 || status === 501) && !isDeleteConfirmation(e.detail)) {
    window.location.href = status === 500 ? "/error" : "/not-allowed";
    return;
  }

  try {
    const error = JSON.parse(e.detail.xhr.responseText);

    // For validation errors, check if there is an HTMX target element to dispatch
    // the error to, which should have a data-error attribute.
    const htmxTarget = e.detail.target;
    const target = htmxTarget?.hasAttribute("data-error")
      ? htmxTarget
      : htmxTarget?.querySelector("[data-error]");

    // Set the status codes for which an inline error message should be displayed instead of a toast notification,
    // if the target element has a data-error attribute.
    const inlineErrorMessageStatus =
      status === 400 ||
      status === 422 ||
      (status === 404 && target?.hasAttribute("data-error-404"));

    // If the target element has a data-error attribute and the status code is one of the inline error message status codes,
    // display the error message inline.
    if (target && inlineErrorMessageStatus) {
      const showClosestSelector = target.getAttribute?.(
        "data-error-show-closest",
      );
      const wrapper = showClosestSelector
        ? target.closest?.(showClosestSelector)
        : null;
      if (wrapper) {
        wrapper.classList.remove("d-none");
      }

      // Check if the data-error-no-message attribute is present on the target element.
      // When this attribute is present, the server error message will not be displayed.
      // An error message inside the HTML template will be displayed instead.
      if (target.hasAttribute("data-error-no-message")) {
        return;
      }

      // If the error_detail property is present, insert the first error message into the target element.
      if (error?.error_detail) {
        target.innerHTML = error.error_detail[0].error;
        return;
      }

      // If the error property is present, insert the error message into the target element.
      if (error?.error) {
        target.innerHTML = error.error;
        return;
      }
    }

    // Otherwise, display a notification. Forms with jQuery validation can
    // still receive server-side errors that have no field-level target.
    if (error?.error) {
      notyf.error("Error: " + error.error);
    } else {
      notyf.error("An unknown error occurred");
    }
  } catch (err) {
    console.error("Failed to parse error response:", err);
    notyf.error("An unknown error occurred");
  }
});

htmx.onLoad(() => {
  localizeTimestamps();
});

// Localize timestamps to the user's locale.
function localizeTimestamps() {
  const timestamps = document.querySelectorAll("time[data-local]");
  timestamps.forEach((timestamp) => {
    const datetime = new Date(timestamp.getAttribute("datetime"));
    timestamp.textContent = datetime.toLocaleString(undefined, {
      localeMatcher: "best fit",
      dateStyle: "medium",
      timeStyle: "short",
    });
  });
}

// Listen for a successful post, put, or delete request and display a toast notification.
document.body.addEventListener("htmx:afterRequest", (e) => {
  if (!e.detail.successful) {
    return;
  }

  // Only skip toast if the target element (not the triggering element) has data-stayopen="true"
  // This prevents toasts for validation requests but allows them for form submissions
  const targetElement = e.detail.target;
  const stayopen =
    targetElement?.hasAttribute("data-stayopen") &&
    targetElement.getAttribute("data-stayopen") === "true";

  if (stayopen) {
    return;
  }

  if (e?.detail.requestConfig.verb === "delete" && e?.detail?.successful) {
    const xhr = e.detail.xhr;
    const triggerHeader = xhr.getResponseHeader("HX-Trigger");
    notyf.success(getSuccessMessage(triggerHeader));
  }
});

// Generate toast success message from the HX-Trigger header.
function getSuccessMessage(header) {
  // Display a generic success message if the HX-Trigger header is not present.
  if (!header) {
    return "Success! Your changes have been saved.";
  }

  // Parse the HX-Trigger header to get the resource and action.
  const headerArray = header.split("-");
  const resource = headerArray.slice(0, headerArray.length - 1).join(" ");
  const action = headerArray[headerArray.length - 1];
  return `Success! The ${resource} has been ${action}.`;
}

// Initialize tooltips after HTMX requests.
document.body.addEventListener("htmx:afterSettle", (e) => {
  const target = e.detail?.target;
  const tooltips = document.querySelectorAll('[data-bs-toggle="tooltip"]');
  if (tooltips.length > 0) {
    tooltips.forEach((tooltip) => {
      bootstrap.Tooltip.getOrCreateInstance(tooltip);
    });
  }

  if (target) bindTruncateToggles(target);
});

document.body.addEventListener("htmx:beforeCleanupElement", ({ detail: { elt } }) => {
  if (!elt?.matches?.('[data-bs-toggle="tooltip"]')) return;

  const tooltip = bootstrap.Tooltip.getInstance(elt);
  if (!tooltip) return;

  // Bootstrap links a visible or fading tooltip to its trigger through aria-describedby.
  const tip = document.getElementById(elt.getAttribute("aria-describedby"));
  if (!tip?.classList.contains("tooltip")) {
    tooltip.dispose();
    return;
  }

  // Start closing the tooltip before HTMX removes its trigger. Bootstrap still needs
  // the instance until the fade finishes and it emits hidden.bs.tooltip.
  elt.addEventListener("hidden.bs.tooltip", () => tooltip.dispose(), { once: true });
  tooltip.hide();
});

// Add custom validation methods to jQuery validate.
export function addValidationMethods(methods) {
  Object.entries(methods).forEach(([name, config]) => {
    $.validator.addMethod(name, config.validator, config.message);
  });
}

export function formValidation(formID) {
  $(formID).validate({
    // Select2 hides the native <select>, but it needs to be validated to display required errors.
    ignore: ":hidden:not(.select2-hidden-accessible)",
    errorElement: "span",
    errorClass: "invalid-feedback",
    highlight: function (element) {
      $(element).addClass("is-invalid");
    },
    unhighlight: function (element) {
      $(element).removeClass("is-invalid");
    },
    errorPlacement: function (error, element) {
      error.addClass("text-danger");

      // Place error for an input group after the whole group
      // and not only after the input.
      const inputGroup = element.closest(".input-group");

      if (inputGroup.length) {
        error.insertAfter(inputGroup);
      } else if (element.hasClass("select2")) {
        error.insertAfter(element.next(".select2-container"));
      } else if (element.attr("type") === "radio") {
        error.insertAfter(element.closest("fieldset"));
      } else {
        error.insertAfter(element);
      }
    },
  });
}

export function clearFormErrors(formElement) {
  const errorElements = formElement.querySelectorAll("[data-error]");
  if (errorElements.length > 0) {
    errorElements.forEach((el) => {
      el.innerHTML = "";
    });
  }
}

// jQuery Validate only re-checks a field on focus, blur, keyup, and click. Select2 hides the
// native select and renders its dropdown outside the form, so none of those fire and required
// errors linger after a selection. Re-check the field on the change event Select2 dispatches.
export function enableSelect2Validation(formSelector) {
  $(document).on("change", `${formSelector} select.select2`, function () {
    const validator = this.form ? $(this.form).data("validator") : null;
    if (validator) {
      validator.element(this);
    }
  });
}

// Reset a modal form if a user clicks the close button.
$(document).on("hidden.bs.modal", ".modal", function () {
  const $form = $(this).find("form");

  const mediaText = document.querySelectorAll(".media-dropzone-text");
  for (const text of mediaText) {
    text.textContent =
      "Supported file types: Image (.gif, .jpg, .jpeg, .png, .tiff), Audio (.mp3, .wav), Document (.md, .pdf, .txt)";
  }

  if ($form.length > 0) {
    $form[0].reset();

    // A native reset restores the underlying select value, but select2 renders from its
    // own state and only re-reads the element on change. Dispatch an event before the validation
    // reset below, since the change re-runs validation on the now empty field.
    $form.find("select.select2").each(function () {
      this.dispatchEvent(new Event("change", { bubbles: true }));
    });

    // Clear jQuery Validation errors.
    const validator = $form.data("validator");
    if (validator) {
      validator.resetForm();
    }

    // Clear specific error utility classes to ensure fields don't
    // remain in an invalid state.
    $form.find(".error").removeClass("error");
    $form.find(".is-invalid").removeClass("is-invalid");
    $form.find(".is-valid").removeClass("is-valid");

    // Clear inline error messages from data-error elements.
    clearFormErrors($form[0]);
  }
});

// Initialize modal events.
initializeDeleteModal();
initializeAgentModalEvents();
initializeExperimentModalEvents();
initializeReviewModalEvents();
initializeLLMModalEvents();
initializeMetricModalEvents();
initializeTaskModalEvents();
initializeTestCaseModalEvents();
initializeToolModalEvents();
initializeCatalogRuleEvents();
initializeMediaModalEvents();
initializeProviderEvents();
initializeProviderCredentialModalEvents();
