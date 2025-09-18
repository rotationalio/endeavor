document.body.addEventListener('htmx:configRequest', (e) => {
  // Ensure the accept type for all HTMX requests is HTML partials.
  e.detail.headers['Accept'] = 'text/html'

  // Ensure that any CSRF token is included in HTMX requests.
  const csrfToken = getCookie('csrf_token');
  if (csrfToken) {
    e.detail.headers['X-CSRF-Token'] = csrfToken;
  }
});

// Initialize and set Notyf config to display toast notifications.
const notyf = new Notyf({
  duration: 5000,
  ripple: false,
});

// Ensure that all 500 errors redirect to the error page; otherwise display a toast
// notification with the error message.
document.body.addEventListener('htmx:responseError', (e) => {
  switch (e.detail.xhr.status) {
    case 500:
      window.location.href = '/error';
      break;
    case 501:
      window.location.href = '/not-allowed';
      break;
    default:
      try {
        const error = JSON.parse(e.detail.xhr.responseText);

        // Populate error details into the data-error attribute
        const target = document.querySelector('[data-error]');
        if (target) {
          if (error?.error_detail) {
            target.innerHTML = error.error_detail[0].error;
            return;
          }

          if (error?.error) {
            target.innerHTML = error.error;
            return;
          }
        }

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

// Listen for a successful post, put, or delete request and display a toast notification.
document.body.addEventListener('htmx:afterRequest', (e) => {
  const stayopen = document.querySelector('[data-stayopen="true"]');
  if (stayopen) {
    return
  }

  if ((e?.detail.requestConfig.verb === "post" || e?.detail.requestConfig.verb === "put" || e?.detail.requestConfig.verb === "delete") && e?.detail?.successful) {
    const xhr = e.detail.xhr;
    const triggerHeader = xhr.getResponseHeader('HX-Trigger');
    notyf.success(getSuccessMessage(triggerHeader));
  }
})

// Generate toast success message from the HX-Trigger header.
function getSuccessMessage(header) {
  const headerArray = header.split('-');
  const resource = headerArray.slice(0, headerArray.length - 1).join(' ');
  const action = headerArray[headerArray.length - 1];
  return `Success! The ${resource} has been ${action}.`;
}

// Close modals after form submission if hx-swap is set to none.
document.body.addEventListener("htmx:afterRequest", (e) => {
  if (!e.detail.successful) {
    return
  }


  const stayopen = document.querySelector('[data-stayopen="true"]');
  if (stayopen) {
    return
  }

  // Get the modal that contains the form.
  const deleteModal = e.detail.target.id === 'deleteModalContent';
  const openModal = document.querySelector('.modal.show')

  // Close the modal if the request is successful.
  if ((e.detail.requestConfig.verb === 'delete' || e.detail.requestConfig.verb === 'put' || e.detail.requestConfig.verb === 'post') && (deleteModal || openModal)) {
    const closeModal = deleteModal ? document.getElementById('deleteModal') : openModal;
    if (closeModal) {
      const modalInstance = bootstrap.Modal.getInstance(closeModal);
      if (modalInstance) {
        modalInstance.hide();
      }
    }
  }
});

// Initialize tooltips after HTMX requests.
document.body.addEventListener("htmx:afterSettle", (e) => {
  const tooltips = document.querySelectorAll('[data-bs-toggle="tooltip"]');
  if (tooltips.length > 0) {
    tooltips.forEach((tooltip) => {
      new bootstrap.Tooltip(tooltip);
    });
  }
});

// Add custom validation methods to jQuery validate.
export function addValidationMethods(methods) {
  Object.entries(methods).forEach(([name, config]) => {
    $.validator.addMethod(name, config.validator, config.message);
  });
}

export function formValidation(formID) {
  $(formID).validate({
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
      if (element.hasClass("select2")) {
        error.insertAfter(element.next(".select2-container"));
      } else if (element.attr("type") === "radio") {
        error.insertAfter(element.closest("fieldset"));
      } else {
        error.insertAfter(element);
      }
    },
  });
}

export function smartWizard(formID) {
  $(formID)
    .smartWizard({
      theme: "dots",
      justified: true,
      autoAdjustHeight: false,
      toolbar: {
        extraHtml:
          '<button type="submit" class="btn btn-success" id="submitBtn">Submit</button>',
      },
    })
    .on(
      "leaveStep",
      function (
        e,
        anchorObject,
        currentStepIndex,
        nextStepIndex,
        stepDirection
      ) {
        if (stepDirection === "backward") {
          return true;
        }

        const isValid = $(formID).valid();
        if (!isValid) {
          return false;
        }
        return true;
      }
    )
    .on("showStep", function (e, anchorObject, stepIndex, stepDirection) {
      const stepCount = $(formID).smartWizard("getStepInfo");
      if (stepIndex === stepCount.totalSteps - 1) {
        $("#submitBtn").show();
      } else {
        $("#submitBtn").hide();
      }
    });
}

const select2Options = {
  theme: "bootstrap-5",
  width: "100%",
  placeholder: $(this).data("placeholder"),
  dropdownParent: $("body"), // Append dropdown to the body to avoid overflow issues.
  minimumResultsForSearch: Infinity, // Temporarily hide search box until the full width issue is resolved.
};

export function initializeSelect2() {
  $(".select2").each(function () {
    $(this).wrap(
      "<div class='select2-custom-wrapper' style='position:relative;'></div>"
    ).select2(select2Options);
  });
}

export function initializeRepeater() {
  $(".repeater").repeater({
    isFirstItemUndeletable: true,
    // Reinitialize select2 for newly added elements.
    show: function () {
      $(this).slideDown();

      // Reinitialize Select2 for select elements added to the form.
      $(".select2-container").remove();
      $(".repeater-sel").select2(select2Options);

      // Reinitialize tooltips for newly added elements.
      $(this).find('[data-bs-toggle="tooltip"]').tooltip();
    },
    hide: function (deleteElement) {
      $(this).slideUp(() => {
        deleteElement();
      });
    },
  });
}

export function getCookie(name) {
  const nameEQ = name + "=";
  const cookies = document.cookie.split(';');

  for (let cookie of cookies) {
    // Remove leading whitespace
    while (cookie.charAt(0) === ' ') {
      cookie = cookie.substring(1);
    }

    // If cookie starts with the desired name, return its value, less the name part
    if (cookie.indexOf(nameEQ) === 0) {
      return cookie.substring(nameEQ.length, cookie.length);
    }
  }

  // Cookie not found
  return null;
}