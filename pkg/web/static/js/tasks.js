import { addValidationMethods, formValidation, initializeRepeater, initializeSelect2, smartWizard } from "./main.js";

$(document).ready(function () {
  const formID = '#taskForm';

  // Validate create task form.
  formValidation(formID);

  // Create custom validation method for input keys.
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

  // Initialize form stepper.
  smartWizard(formID);
  initializeSelect2();

  // TODO: Revert to using the initializeRepeater function once it has been updated to accept multiple repeater elements.
  const select2Options = {
    theme: "bootstrap-5",
    width: "100%",
    placeholder: $(this).data("placeholder"),
    dropdownParent: $("body"), // Append dropdown to the body to avoid overflow issues.
    minimumResultsForSearch: Infinity, // Temporarily hide search box until the full width issue is resolved.
  };


  // Set configuration for the repeater used to add/delete test cases.
  $(".repeater").repeater({
    isFirstItemUndeletable: true,
    // Reinitialize select2 for newly added elements.
    show: function () {
      $(this).slideDown();
      updateTestCaseTitle();
      updateTestCaseTabs();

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
        updateTestCaseTabs();
      })
    },
    // Set configuration for nested repeater used to add/delete test case inputs.
    repeaters: [{
      selector: ".inner-repeater",
      isFirstItemUndeletable: true,
      show: function () {
        $(this).slideDown();
        $(".select2-container").remove();
        $(".repeater-sel").select2(select2Options);
        updateInputText($(this).closest('.test-cases-tabs'));
      },
      hide: function (deleteElement) {
        const $item = $(this);
        const $container = $item.closest('.test-cases-tabs');

        $item.slideUp(() => {
          deleteElement.call(this);

          // Ensure the input has been removed from the DOM before updating the label text.
          requestAnimationFrame(() => {
            updateInputText($container);
          });
        });
      },
    }],
  })
});

// Update the collapse component's title as users add and delete test cases.
function updateTestCaseTitle() {
  $(".testcase-num").each(function (index) {
    $(this).text(index + 1);
  })

  // Ensure the collapse IDs and button target attributes are unique.
  $("#test-cases").each(function (index) {
    const collapse = $(this).find(".collapse");
    const bttn = $(this).find('[data-bs-toggle="collapse"]');
    const newID = `test-cases-${index}`;
    collapse.attr("id", newID);
    bttn.attr("data-bs-target", `#${newID}`);
    bttn.attr("aria-controls", `#${newID}`);
  });
};

// Update the test case tabs to ensure unique IDs for each tab and tab pane.
// This is necessary when multiple test cases are added to the form.
function updateTestCaseTabs() {
  $(".test-cases-tabs").each(function (caseIndex) {
    const $tabLinks = $(this).find(".nav-link");
    const $tabs = $(this).find(".tab-pane");

    $tabLinks.each(function (tabIndex) {
      const newID = `tc${caseIndex + 1}-tab-${tabIndex + 1}`;
      $(this).attr("href", `#${newID}`);
    });

    $tabs.each(function (tabIndex) {
      const newID = `tc${caseIndex + 1}-tab-${tabIndex + 1}`;
      $(this).attr("id", newID);
    })
  })
}

// Add index to input labels and input IDs to ensure uniqueness.
function updateInputText(context) {
  $(context).find(".input-label").each(function (index) {
    const $div = $(this).closest(".mb-4");
    const $input = $div.find(".input-box");

    $(this).text(`Input ${index + 1}`);
    $(this).attr("for", `input-${index + 1}`);
    $input.attr("id", `input-${index + 1}`);
  });
};

// Get the task form data and transform for submission to the server.
document.body.addEventListener("htmx:configRequest", (e) => {
  if (!e.detail.target.hasAttribute('data-transform-task')) return;

  e.preventDefault();

  // Get the form data from the form element that triggered the event
  // and create an iterable object.
  const form = e.detail.target.closest('form') || e.detail.target;
  const formData = new FormData(form);
  const taskData = Object.fromEntries(formData.entries());

  // Create the task object that will be sent to the backend.
  const task = {
    name: taskData.name,
    description: taskData.description,
    metrics: [],
    test_cases: [],
  }

  const metricsObj = {}
  const testCasesObj = {}

  // Loop through the taskData to extract metrics and test cases.
  for (let key in taskData) {
    // Metrics
    if (key.startsWith("metrics")) {
      const metricsMatch = key.match(/\[(\d+)\]\[([^\]]+)\]$/);

      if (metricsMatch) {
        const metricsIdx = metricsMatch[1];
        const fieldName = metricsMatch[2];

        if (!metricsObj[metricsIdx]) metricsObj[metricsIdx] = {};
        if (!metricsObj[metricsIdx][fieldName]) metricsObj[metricsIdx][fieldName] = {};

        metricsObj[metricsIdx][fieldName] = taskData[key];
      }
    }

    // Test Cases
    if (key.startsWith("test_cases")) {
      // The test case index will always be 0 since only 1 will be added in the create form.
      const testCaseIndex = '0';

      if (!testCasesObj[testCaseIndex]) {
        testCasesObj[testCaseIndex] = {
          inputs: {},
          // Pass in the output and output_type directly.
          output: taskData[`test_cases[${testCaseIndex}][output]`] || "",
          output_type: taskData[`test_cases[${testCaseIndex}][output_type]`] || ""
        };
      }
    }
  }

  // Add metrics and test cases to the tasks object.
  experiment.tasks[0].metrics = Object.values(metricsObj)
  experiment.tasks[0].test_cases = Object.values(testCasesObj);
})

