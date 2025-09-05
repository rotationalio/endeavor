import { formValidation, initializeSelect2, smartWizard } from "../main.js";

$(document).ready(function () {
  const formID = '#taskForm';

  // Validate create task form.
  formValidation(formID);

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
      updateMetricTitle();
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
      $bttn.attr("aria-controls", `#${newID}`);
    },
    hide: function (deleteElement) {
      $(this).slideUp(() => {
        deleteElement();
        updateMetricTitle();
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
        // updateInputText($(this).closest('.test-cases-tabs'));
      },
      hide: function (deleteElement) {
        const $item = $(this);
        const $container = $item.closest('.test-cases-tabs');

        $item.slideUp(() => {
          deleteElement.call(this);

          // Ensure the input has been removed from the DOM before updating the label text.
          requestAnimationFrame(() => {
            // updateInputText($container);
          });
        });
      },
    }],
  })
});


// Update the collapse component's title as users add and delete metrics.
function updateMetricTitle() {
  $(".metric-num").each(function (index) {
    $(this).text(index + 1);
  })
};

// Update the collapse component's title as users add and delete test cases.
function updateTestCaseTitle() {
  $(".testcase-num").each(function (index) {
    $(this).text(index + 1);
  })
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
    });
  });
};

