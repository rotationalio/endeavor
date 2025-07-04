import { formValidation, initializeRepeater, initializeSelect2 } from "./main.js";

// Initialize jQuery form validator, select2, and repeater in the test cases modal.
// Multiple swap events occur on the task detail page. To ensure that this only occurs once
// we must check the target element's ID. 
document.body.addEventListener("htmx:afterSettle", (e) => {
  if (e.target.id === "testCases") {
    const formID = "createTestCaseForm";
    formValidation(formID);
    initializeSelect2();
    initializeRepeater();
  }
});

document.body.addEventListener("htmx:confirm", (e) => {
  if (!e.detail.target.hasAttribute("data-transform-testcase")) return;
  const path = e.detail.path;
  e.preventDefault();

  // Get the form data from the form element that triggered the event
  // and create an iterable object.
  const form = e.detail.target.closest("form") || e.detail.target;
  const formData = new FormData(form);
  const testCaseData = Object.fromEntries(formData.entries());

  const testCases = {
    inputs: {},
    output: testCaseData.output,
    output_type: testCaseData.output_type,
  }

  for (let key in testCaseData) {
    if (key.includes("inputs[")) {
      const inputKeyMatch = key.match(/\[(\d+)\]\[([^\]]+)\]$/);
      if (inputKeyMatch) {
        const inputIndex = inputKeyMatch[1];
        const fieldName = inputKeyMatch[2];

        if (fieldName === "key") {
          const inputKey = testCaseData[key];
          if (inputKey) {
            if (!testCases.inputs[inputKey]) {
              testCases.inputs[inputKey] = {};
            }
            testCases.inputs[inputKey].value = testCaseData[`inputs[${inputIndex}][value]`];
            testCases.inputs[inputKey].type = testCaseData[`inputs[${inputIndex}][type]`];
          }
        }
      }
    }
  }
  fetch(path, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      "HX-Request": "true",
    },
    body: JSON.stringify(testCases),
  }).then(response => {
    if (response.ok) {
      const testCaseModal = document.getElementById("createTestCaseModal");
      const testCaseModalInstance = bootstrap.Modal.getInstance(testCaseModal);
      testCaseModalInstance.hide();
      form.reset();
    }
  }).catch(error => {
    console.error('Error:', error);
  })
});