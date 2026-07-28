import { initializeModelsTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeModelsTable(content);
});

// TODO: Filter column data
/* document.addEventListener("htmx:afterSettle", (event) => {
  // Get column data for the table after the list models request.
  if (event.detail.requestConfig.path == "/v2/models") {
    const modelsTable = document.getElementById("models-mock-table");
    // Get table column data.
    // Insert filter options to the dropdown list.
  }
}) */