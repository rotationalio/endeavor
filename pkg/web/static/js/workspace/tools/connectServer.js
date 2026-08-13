import { formValidation } from "../../main.js";

document.addEventListener("DOMContentLoaded", () => {
  const connectServerForm = "#connectServerForm";
  if (document.querySelector(connectServerForm)) {
    formValidation(connectServerForm);
  }
});