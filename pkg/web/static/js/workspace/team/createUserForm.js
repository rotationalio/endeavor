import { formValidation } from "../../../js/main.js";

$(document).ready(function () {
  const formID = '#createUserForm';
  // Validate create user form.
  formValidation(formID);
});
