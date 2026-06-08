import { formValidation } from "../../main";

document.addEventListener("DOMContentLoaded", () => {
  const connectServerForm = "#connectServerForm";
  if (connectServerForm) {
    formValidation(connectServerForm);
  }
});