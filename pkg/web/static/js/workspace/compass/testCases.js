function reindexTestCaseItems(pane) {
  const paneIndex = pane.id.replace("compass-testcase-pane-", "");
  const testCasePanes = pane.querySelectorAll(`[id^="compass-testcase-pane-${paneIndex}"]`);

  testCasePanes.forEach((testCasePane, i) => {
    testCasePane.id = `compass-testcase-pane-${paneIndex}-${i}`;

    // Update the test case headings to reflect the new test case index.
    const heading = testCasePane.querySelector(".test-case-heading");
    if (heading) heading.textContent = `Test Case ${i + 1}`;

    // Update the delete button to point to the correct test case pane.
    const deleteBtn = testCasePane.querySelector(".compass-delete-test-case-bttn");
    if (deleteBtn) {
      deleteBtn.setAttribute("hx-delete", `/v2/compass/testcases?pane=${paneIndex}&test_case=${i}`);
      deleteBtn.setAttribute("hx-target", `#compass-testcase-pane-${paneIndex}-${i}`);
      // Processing the delete button is required to ensure HTMX uses the correct attributes.
      htmx.process(deleteBtn);
    }

    // Update the element ID, name, and associated label for attribute
    // to point to the correct test case.
    ["compass-tc-name-", "compass-tc-context-"].forEach((prefix) => {
      const el = testCasePane.querySelector(`[id^="${prefix}"]`);
      if (!el) return;

      const newId = `${prefix}${paneIndex}-${i}`;
      const label = testCasePane.querySelector(`label[for="${el.id}"]`);
      el.id = newId;
      el.name = el.name.replace(/\.test_cases\[\d+\]\./, `.test_cases[${i}].`);
      if (label) label.setAttribute("for", newId);
    });

    // Hidden text-only modality still needs its name index updated after delete.
    // TODO: delete when Compass URL multimodality is ready.
    // Include "compass-tc-modality-" in the prefix list above when the select is restored.
    const modality = testCasePane.querySelector(`[id^="compass-tc-modality-"]`);
    if (modality) {
      modality.id = `compass-tc-modality-${paneIndex}-${i}`;
      modality.name = modality.name.replace(/\.test_cases\[\d+\]\./, `.test_cases[${i}].`);
    }

    // TODO: uncomment when Compass URL multimodality is ready.
    /*
    testCasePane.querySelectorAll('input[type="checkbox"][name*="attachments"]').forEach((el) => {
      const newId = `compass-tc-media-${paneIndex}-${i}-${el.value}`;
      const label = testCasePane.querySelector(`label[for="${el.id}"]`);
      el.id = newId;
      el.name = `test_cases[${paneIndex}].test_cases[${i}].attachments[]`;
      if (label) label.setAttribute("for", newId);
    });
    */
  });

  // Update the test case count badge.
  const countBadge = pane.querySelector(".compass-testcase-count");
  if (countBadge) countBadge.textContent = testCasePanes.length;

  // Remove the delete button when only 1 test case remains.
  if (testCasePanes.length === 1) {
    const deleteBtn = testCasePanes[0].querySelector(".compass-delete-test-case-bttn");
    if (deleteBtn) deleteBtn.remove();
  }
}

document.addEventListener("compass-test-case-deleted", () => {
  document.querySelectorAll(".compass-testcase-pane").forEach(reindexTestCaseItems);
});
