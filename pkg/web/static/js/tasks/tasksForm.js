import { formValidation, initializeSelect2 } from "../main.js";

$(document).ready(function () {
  const formID = '#createTaskForm';
  // Validate create task form.
  formValidation(formID);
  initializeSelect2();
});

// TODO: Verify if this function is needed in the metrics or test cases forms.
// Update the title of the repeater component.
/* function updateRepeaterTitle(title) {
  $(`${title}`).each(function (index) {
    $(this).text(index + 1);
  })
};
 */

