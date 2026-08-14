import { formValidation } from "../../main.js";
import { initializeTasksTable } from "../tasks/datatables.js";

htmx.onLoad((content) => {
  initializeTasksTable(content);
});

document.body.addEventListener("htmx:afterSettle", () => {
  const editAgentForm = "#editAgentForm";
  if (editAgentForm) {
    formValidation(editAgentForm);
  }

  const createObjectiveForm = "#createObjectiveForm";
  if (createObjectiveForm) {
    formValidation(createObjectiveForm);
  }

  const editObjectiveForm = "#editObjectiveForm";
  if (editObjectiveForm) {
    formValidation(editObjectiveForm);
  }
});