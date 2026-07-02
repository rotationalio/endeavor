import { initializeModelProvidersTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeModelProvidersTable(content);
});
