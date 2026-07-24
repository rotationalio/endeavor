import { formValidation } from "../main.js";
import { initializeSelect2 } from "../ui/select2.js";
import { initializeTestCasesTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeTestCasesTable(content);
  initializeSelect2(content, { allowClear: true });
})

document.body.addEventListener("htmx:afterSettle", () => {
  const createTaskForm = "#createTaskForm";
  if (createTaskForm) {
    formValidation(createTaskForm);
  }

  const testCaseForm = "#testCaseForm";
  if (testCaseForm) {
    formValidation(testCaseForm);
  }
});