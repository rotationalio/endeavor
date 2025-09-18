import { formValidation, initializeSelect2 } from "../main.js";

$(document).ready(function () {
  const formID = '#createTaskForm';
  // Validate create task form.
  formValidation(formID);
  initializeSelect2();
});

// Update the title of the repeater component.
/* function updateRepeaterTitle(title) {
  $(`${title}`).each(function (index) {
    $(this).text(index + 1);
  })
};
 */

