// import { formValidation, initializeRepeater, initializeSelect2 } from "./main.js";

// Initialize jQuery form validator, select2, and repeater in the test cases modal.
// Multiple swap events occur on the task detail page. To ensure that this only occurs once
// we must check the target element's ID. 
/* document.body.addEventListener("htmx:afterSettle", (e) => {
  // TODO: If the testcase or metric form is visible, reinitialize the form and dependencies.
  // TODO: Make modal wider
  // TODO: Make it so that the collapse works as it does on the task form
    const formID = "createTestCaseForm";
    formValidation(formID);
    initializeSelect2();
    initializeRepeater();
});

// 

document.body.addEventListener("htmx:configRequest", (e) => {
  if (!e.detail.target.hasAttribute("data-transform-testcase")) return;
  // Get the request parameters.
  const params = e.detail.parameters;

  const inputsObj = {}

  // Loop through the params and extract the inputs data.
  for (const key in params) {
    if (key.includes("inputs[")) {
      const inputKeyMatch = key.match(/\[(\d+)\]\[([^\]]+)\]$/);
      if (inputKeyMatch) {
        const inputIndex = inputKeyMatch[1];
        const fieldName = inputKeyMatch[2];

        if (!inputsObj[inputIndex]) {
          inputsObj[inputIndex] = {};
        }

        inputsObj[inputIndex][fieldName] = params[key];
        // Remove initial inputs from the params.
        delete params[key];
      }
    }
  }

  // Loop through the inputs object and add inputs to the params in the expected format.
  for (const idx in inputsObj) {
    const inputs = inputsObj[idx]
    if (inputs.key) {
      params[`inputs[${inputs.key}][value]`] = inputs.value;
      params[`inputs[${inputs.key}][type]`] = inputs.type;
    }
  }
});

// Reset the form and remove any additional repeater items after a successful request. Bootstrap doesn't reset forms by default,
// so it must be done manually since the page won't be refreshed after test cases are added.
document.body.addEventListener("htmx:afterRequest", (e) => {
  if (e.detail.target.id === "createTestCaseForm" && e.detail.successful) {
    e.detail.target.reset();

    const repeaterItems = document.querySelectorAll("[data-repeater-item]");
    if (repeaterItems.length > 1) {
      for (let i = 1; i < repeaterItems.length; i++) {
        repeaterItems[i].remove();
      }
    }
  }
}); */