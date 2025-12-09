import { formValidation } from "../../../js/main.js";

$(document).ready(function () {
  const formID = '#createUserForm';
  // Validate create user form.
  formValidation(formID);
});

document.body.addEventListener("htmx:afterRequest", (e) => {
  // Hide and reset the create user modal after a successful POST request.
  if (e.detail.requestConfig.verb === "post" && e.detail.target.id === "createUserForm" && e.detail.successful) {
    const createUserModal = bootstrap.Modal.getInstance(document.getElementById("createUserModal"));
    createUserModal.hide();
    e.detail.target.reset();
  }
});
