// Initialize and set Notyf config to display toast notifications.
const notyf = new Notyf({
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

// Handle errors when we cannot connect to Quarterdeck or the backend.
document.body.addEventListener("htmx:sendError", (e) => {
  console.error("could not load authentication htmx partial");
  e.detail.target.innerHTML = `
    <div class="alert alert-danger" role="alert">
      <div class="alert-icon">
        <i class="far fa-fw fa-times-circle"></i>
      </div>
      <div class="alert-message">
        Authentication unavailable &mdash; please try again later.
      </div>
    </div>
  `;
});

// Handles configured CSRF rejections first, then preserves the existing authentication error behavior.
document.body.addEventListener("htmx:responseError", (e) => {
  if (showCSRFErrorToast(e.detail.xhr)) {
    e.preventDefault();
    return;
  }

  switch (e.detail.xhr.status) {
    case 500:
      window.location.href = "/error";
      break;
    case 501:
      window.location.href = "/not-allowed";
      break;
    default:
      try {
        const error = JSON.parse(e.detail.xhr.responseText);
        if (error?.error) {
          notyf.error("Error: " + error.error);
        } else {
          notyf.error("An unknown error occurred");
        }
      } catch (err) {
        console.error("Failed to parse error response:", err);
        notyf.error("An unknown error occurred");
      }
  }
});
