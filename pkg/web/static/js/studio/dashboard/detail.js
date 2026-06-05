import { formValidation } from "../../main";

document.body.addEventListener("htmx:afterSettle", () => {
  const editAgentForm = "#editAgentForm";
  if (editAgentForm) {
    formValidation(editAgentForm);
  }
});