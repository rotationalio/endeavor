document.body.addEventListener('htmx:configRequest', (e) => {
  e.detail.headers["Accept"] = "text/html";
});

/* const notyf = new Notyf({
  duration: 5000,
  ripple: false,
});

document.body.addEventListener('htmx:responseError', (e) => {
  const error = JSON.parse(e.detail.xhr.responseText);
  notyf.error(error?.error)
}) */

/* // Display toast notifications after a successful request
document.body.addEventListener('htmx:afterRequest', (e) => {
  if (e?.detail?.successful) {
    notyf.success(e?.detail?.xhr?.statusText);
  }
}) */

  // Close modals after form submission if hx-swap is set to none.
  document.body.addEventListener('htmx:afterRequest', (e) => {
    // Get the form that triggered the submit event.
    const form = e.detail.target.closest('form');
    if (!form || form.getAttribute('hx-swap') !== 'none') {
      return;
    }

    // Get the modal that contains the form.
    const modal = form.closest('.modal');
    if (!modal) {
      return;
    }

    // Close the modal if the request is successful.
    if (e.detail.successful) {
      const modalInstance = bootstrap.Modal.getInstance(modal);
      if (modalInstance) {
        modalInstance.hide();      
      }
    }
  })

// Initialize tooltips after HTMX requests.
document.body.addEventListener('htmx:afterSettle', (e) => {
  const tooltips = document.querySelectorAll('[data-bs-toggle="tooltip"]');
  if (tooltips.length > 0) {
    tooltips.forEach(tooltip => {
      new bootstrap.Tooltip(tooltip);
    });
  }
})

// Add custom validation methods to jQuery validate.
export function addValidationMethods(methods) {
  Object.entries(methods).forEach(([name, config]) => {
    $.validator.addMethod(name, config.validator, config.message);
  });
};
