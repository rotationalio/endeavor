import { initializeTeamTable } from "./datatables.js";

htmx.onLoad((content) => {
  initializeTeamTable(content);
});