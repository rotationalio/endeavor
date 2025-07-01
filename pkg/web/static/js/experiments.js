import { addValidationMethods } from "./main.js";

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

  addValidationMethods({
    uniqueKey: {
      validator: function (value, element) {
        let duplicateCount = 0;
        if (value !== "") {
          $form.find("[data-unique='key']").each(function () {
            if ($(this).val().trim() === value.trim()) {
              duplicateCount++;
            };
          });
        };
        return duplicateCount <= 1;
      },
      message: "The input key must be unique."
    },
    lowercase: {
      validator: function (value, element) {
        return /^[a-z0-9_-]+$/.test(value);
      },
      message: "The input key must be lowercase and may only contain numbers, underscores, and hyphens."
    },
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
  })

  /* $(".select2").each(function () {
    $(this)
      .wrap("<div class='select2-custom-wrapper' style='position:relative;'></div>")
      .select2({
        theme: "bootstrap-5",
        width: "100%",
        placeholder: $(this).data("placeholder"),
        dropdownParent: $("body"), // Append dropdown to the body to avoid overflow issues.
        minimumResultsForSearch: Infinity, // Temporarily hide search box until the full width issue is resolved.
      });
  }) */
});

const select2Options = {
  theme: "bootstrap-5",
  width: "100%",
  placeholder: $(this).data("placeholder"),
  dropdownParent: $("body"), // Append dropdown to the body to avoid overflow issues.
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

// Get the experiment form data and transform for submission to the server.
document.body.addEventListener("htmx:confirm", (e) => {
  if (!e.detail.target.hasAttribute('data-transform-experiment')) return;

  e.preventDefault();

  // Get the form data from the form element that triggered the event
  // and create an iterable object.
  const form = e.detail.target.closest('form') || e.detail.target;
  const formData = new FormData(form);
  const experimentData = Object.fromEntries(formData.entries());

  // Create the experiment object that will be sent to the backend.
  const experiment = {
    name: experimentData.name,
    description: experimentData.description,
    tasks: [
      {
        name: experimentData["tasks[0][name]"],
        description: experimentData["tasks[0][description]"],
        type: experimentData["tasks[0][type]"],
        prompt_templates: [{
          name: experimentData["tasks[0][prompt_templates][0][name]"],
          messages: [],
        }],
        metrics: [],
        test_cases: [],
      }
    ]
  }

  const metricsObj = {}
  const templatesObj = {}
  const testCasesObj = {}

  // Loop through the experimentData to extract metrics, templates, and test cases
  // so that they may be added to the tasks object.
  for (let key in experimentData) {
    // Metrics
    if (key.startsWith("tasks[0][metrics]")) {
      const metricsMatch = key.match(/\[(\d+)\]\[([^\]]+)\]$/);

      if (metricsMatch) {
        const metricsIdx = metricsMatch[1];
        const fieldName = metricsMatch[2];

        if (!metricsObj[metricsIdx]) metricsObj[metricsIdx] = {};
        if (!metricsObj[metricsIdx][fieldName]) metricsObj[metricsIdx][fieldName] = {};

        metricsObj[metricsIdx][fieldName] = experimentData[key];
      }
    }

    // Prompt Templates
    if (key.startsWith("tasks[0][prompt_templates][0][messages]")) {
      const templatesMatch = key.match(/\[messages\]\[(\d+)\]\[([^\]]+)\]$/);

      if (templatesMatch) {
        let messageIdx = templatesMatch[1]
        let fieldName = templatesMatch[2]

        if (!templatesObj[messageIdx]) {
          templatesObj[messageIdx] = {};
        }

        templatesObj[messageIdx][fieldName] = experimentData[key]
      }
    }

    // Test Cases
    if (key.startsWith("tasks[0][test_cases]")) {
      // The test case index will always be 0 since only 1 will be added in the create form.
      const testCaseIndex = '0';

      if (!testCasesObj[testCaseIndex]) {
        testCasesObj[testCaseIndex] = {
          inputs: {},
          // Pass in the output and output_type directly.
          output: experimentData[`tasks[0][test_cases][${testCaseIndex}][output]`] || "",
          output_type: experimentData[`tasks[0][test_cases][${testCaseIndex}][output_type]`] || ""
        };
      }

      if (key.includes('[inputs]')) {
        // Get fields inside the inputs repeater.
        const inputKeyMatch = key.match(/\[inputs\]\[(\d+)\]\[(\w+)\]$/);

        if (inputKeyMatch) {
          const inputIndex = inputKeyMatch[1];
          const fieldName = inputKeyMatch[2];

          // Get the input key from the form input.
          const inputKey = experimentData[`tasks[0][test_cases][${testCaseIndex}][inputs][${inputIndex}][key]`];

          if (inputKey && (fieldName === 'value' || fieldName === 'type')) {
            // Initialize the input object if needed
            if (!testCasesObj[testCaseIndex].inputs[inputKey]) {
              testCasesObj[testCaseIndex].inputs[inputKey] = {};
            }

            // Set value and type for each input.
            testCasesObj[testCaseIndex].inputs[inputKey][fieldName] = experimentData[key];
          }
        }
      }
    }
  }

  // Add metrics, templates, and test cases to the experiment object.
  experiment.tasks[0].metrics = Object.values(metricsObj)
  experiment.tasks[0].prompt_templates[0].messages = Object.values(templatesObj)
  experiment.tasks[0].test_cases = Object.values(testCasesObj);

  // The fetch API is used because replacing the form parameters with the experiment object
  // resulted in an [object Object] being sent in the tasks array.
  // This is a workaround to ensure the data is sent correctly.
  // TODO: Remove and use htmx attributes to send the data.
  fetch("/v1/experiments", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "HX-Request": "true",
    },
    body: JSON.stringify(experiment),
  }).then(response => {
    const hxRedirect = response.headers.get("HX-Redirect");
    if (hxRedirect) {
      window.location.href = hxRedirect;
      return;
    }
  })
})

