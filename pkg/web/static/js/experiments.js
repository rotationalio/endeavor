$(document).ready(function () {
  // Initialize experiments form validator.
  const $form = $('#experimentsForm');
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

  // Initialize smart wizard for the create experiments form.
  $('#experimentsForm').smartWizard({
    theme: "dots",
    justified: true,
    autoAdjustHeight: false, // Disable auto height adjustment to prevent issues with fixed height.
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
    if (stepIndex === 2 || stepIndex === 3) {
      $('#submitBtn').show();
    } else {
      $('#submitBtn').hide();
    }
  });

  const select2Options = {
    theme: "bootstrap-5",
    width: "100%",
    placeholder: $(this).data("placeholder"),
    dropdownParent: $("#experimentsForm"), // Append dropdown to the form to avoid overflow issues.
    minimumResultsForSearch: Infinity, // Temporarily hide search box until the full width issue is resolved.
  };

  // Initialize Select2 for select elements in the create experiments form.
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
      updateTestCaseTitle();

      // Reinitialize Select2 for select elements added to the form.
      $(".select2-container").remove();
      $(".repeater-sel").select2(select2Options);

      // Make collapse IDs unique for each added test case.
      const idx = $(".repeater > [data-repeater-list] > [data-repeater-item]").length
      const $collapse = $(this).find(".collapse");
      const $bttn = $(this).find('[data-bs-toggle="collapse"]');

      const newID = `test-cases-${idx}`;
      $collapse.attr("id", newID);
      $bttn.attr("data-bs-target", `#${newID}`);
    },
    hide: function (deleteElement) {
      $(this).slideUp(() => {
        deleteElement();
        updateTestCaseTitle();
      })
    },
    // Set configuration for nested repeater used to add/delete test case inputs and types.
    repeaters: [{
      selector: ".inner-repeater",
      isFirstItemUndeletable: true,
      show: function () {
        $(this).slideDown();
        $(".select2-container").remove();
        $(".repeater-sel").select2(select2Options);
      }
    }],
  })
});

// Update the collapse component's title as users add and delete test cases.
function updateTestCaseTitle() {
  $(".testcase-num").each(function (index) {
    $(this).text(index + 1);
  })
}