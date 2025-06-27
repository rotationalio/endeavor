$(document).on("htmx:afterSettle", function (e) { 
  const $form = $("#addTaskForm")

  $form.smartWizard({
    theme: "dots",
    justified: true,
    autoAdjustHeight: false,
    toollbar: {
      extraHtml: '<button type="submit" class="btn btn-success" id="submitBtn">Submit</button>',
    }
  }).on("leaveStep", function (e, anchorObject, currentStepIndex, nextStepIndex, stepDirection) {
    if (stepDirection === "backward") {
      return true;
    }

    /* const isValid = $form.valid();
    if (!isValid) {
      return false;
    }
    return true; */
  }).on("showStep", function (e, anchorObject, stepIndex, stepDirection) {
    if (stepIndex === 2) {
      $('#submitBtn').show();
    } else {
      $('#submitBtn').hide();
    }
  })
})