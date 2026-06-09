import { formValidation } from "../../main.js";
import { initializeSelect2 } from "../../ui/select2.js";

document.body.addEventListener("htmx:afterSettle", () => {
  const createTaskForm = "#createTaskForm";
  if (createTaskForm) {
    formValidation(createTaskForm);
  }
});

htmx.onLoad((content) => {
  initializeSelect2(content);
});
