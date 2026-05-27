import { initializeSelect2 } from "../../ui/select2.js";

let selectedTaskID = null;

document.addEventListener('htmx:beforeRequest', (e) => {
  const clickedTaskButton = e.detail.elt;
  const taskID = clickedTaskButton.getAttribute("data-task-id");

  if (!clickedTaskButton || !taskID) return;
  selectedTaskID = taskID;

  // Set the selected task ID on the experiments select container as a dataset attribute.
  const experimentSelect = document.getElementById("experimentSelect");
  if (experimentSelect) {
    experimentSelect.dataset.selectedTaskId = taskID;
  }

  // Check if the clicked task button is already active.
  const isActive = clickedTaskButton.classList.contains("active");

  // Remove the active class from all task buttons.
  if (!isActive) {
    document.querySelectorAll(".list-group-item").forEach(btn => {
      btn.classList.remove("active");
    });

    // Set active class on the clicked task button.
    clickedTaskButton.classList.add("active");
  }
});

// Initialize select2
htmx.onLoad((content) => {
  initializeSelect2(content)
})