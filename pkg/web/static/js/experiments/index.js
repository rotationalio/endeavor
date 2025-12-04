 let selectedTaskID = null;

 document.addEventListener('htmx:beforeRequest', (e) => {
  const taskID = e.detail.elt.getAttribute("data-task-id");
  if (taskID) {
    selectedTaskID = taskID;

    const clickedButton = e.detail.elt;
    const isActive = clickedButton.classList.contains("active");

    if (!isActive) {
      document.querySelectorAll(".list-group-item").forEach(btn => {
        btn.classList.remove("active");
      });

      clickedButton.classList.add("active");
    }
  }
 })