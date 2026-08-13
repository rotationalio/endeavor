import { formValidation } from "../../main.js";

document.body.addEventListener("htmx:afterSettle", () => {
  const connectServerForm = "#connectServerForm";
  if (document.querySelector(connectServerForm)) {
    formValidation(connectServerForm);
  }
});