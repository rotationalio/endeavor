$(document).on("htmx:afterSettle", function (e) {
  const $form = $("#addTaskForm")

    $form.validate({
    errorElement: 'span',
    errorClass: 'invalid-feedback',
    highlight: function (element) {
      $(element).addClass('is-invalid');
    },
    unhighlight: function (element) {
      $(element).removeClass('is-invalid');
    },
    errorPlacement: function (error, element) {
      error.addClass('text-danger');
      if (element.hasClass('select2')) {
        error.insertAfter(element.next('.select2-container'));
      } else if (element.attr('type') === 'radio') {
        error.insertAfter(element.closest('fieldset'));
      } else {
        error.insertAfter(element);
      }
    }
  });

  $form.smartWizard({
    theme: "dots",
    justified: true,
    autoAdjustHeight: false,
    toolbar: {
      extraHtml: '<button type="submit" class="btn btn-success" id="submitBtn">Submit</button>',
    }
  }).on("leaveStep", function (e, anchorObject, currentStepIndex, nextStepIndex, stepDirection) {
    if (stepDirection === "backward") {
      return true;
    }

    const isValid = $form.valid();
    if (!isValid) {
      return false;
    }
    return true;
  }).on("showStep", function (e, anchorObject, stepIndex, stepDirection) {
    if (stepIndex === 2) {
      $('#submitBtn').show();
    } else {
      $('#submitBtn').hide();
    }
  })

  const select2Options = {
    theme: "bootstrap-5",
    width: "100%",
    placeholder: $(this).data("placeholder"),
    dropdownParent: $("body"), // Append dropdown to the body to avoid overflow issues.
    minimumResultsForSearch: Infinity, // Temporarily hide search box until the full width issue is resolved.
  };

  $(".select2").each(function () {
    $(this)
      .wrap("<div class='select2-custom-wrapper' style='position:relative;'></div>")
      .select2(select2Options);
  })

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
      })
    },
  });
}) 