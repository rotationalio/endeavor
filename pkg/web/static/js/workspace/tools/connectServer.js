import { formValidation } from "../../main.js";

document.body.addEventListener("DOMContentLoaded", () => {
  const connectServerForm = "#connectServerForm";
  if (document.querySelector(connectServerForm)) {
    formValidation(connectServerForm);
  }
});