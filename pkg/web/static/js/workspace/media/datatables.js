export const mediaTableOptions = {
  paging: true,
  searching: true,
  layout: {
    topStart: [
      {
        search: {
          placeholder: "Search media...",
        },
      },
      () => {
        // Relocate the actions block (defined in the template) into the DataTables
        // top-start layout cell so it sits immediately to the right of the search box.
        const actions = document.getElementById("media-table-actions");
        if (actions) {
          actions.classList.remove("d-none");
          return actions;
        }
        return document.createElement("div");
      },
    ],
    topEnd: null,
    bottomStart: "pageLength",
    bottomEnd: "paging",
    bottom2Start: "info",
  },
  order: [[0, "asc"]],
};
