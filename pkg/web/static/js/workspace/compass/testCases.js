
document.addEventListener("compass-test-case-deleted", (e) => {
  const testCasePane = document.querySelectorAll(".compass-testcase-pane");

  // Update the test case pane IDs and headings to reflect the new test case count.
  testCasePane.forEach((pane, i) => {
    pane.id = `compass-testcase-pane-${i}`;
    pane.setAttribute("aria-labelledby", `compass-testcase-tab-${i}`);

   const heading = pane.querySelector("h3.h4");
   if (heading) heading.querySelector(".test-case-heading").textContent = `Task ${i + 1}`;

   const deleteButton = pane.querySelector(".compass-delete-test-case-bttn");
   if (deleteButton) {
    // Update the delete button attributes to point to the correct test case pane.
    deleteButton.setAttribute("hx-delete", `/v1/compass/testcases?pane=${i}`);
    deleteButton.setAttribute("hx-target", `#compass-testcase-pane-${i}`);

    // Process is necessary to ensure the delete button attributes are updated.
    htmx.process(deleteButton);

    // Update test case form inputs to point to the correct test case pane.

   }
  });

  // Check test case count and remove the delete button if only 1 test case remains.
  if (testCasePane.length === 1) {
    const deleteButton = testCasePane.querySelector(".compass-delete-test-case-bttn");
    if (deleteButton) deleteButton.remove();
  }
});