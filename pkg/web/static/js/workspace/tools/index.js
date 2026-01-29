import { initializeToolsTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeToolsTable(content);
});