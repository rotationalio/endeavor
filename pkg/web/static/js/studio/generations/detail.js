// --------------------------------------------------------------------------------
// HTMX Event Listeners
// --------------------------------------------------------------------------------

document.body.addEventListener("feedback-updated", () => {
  const successMessage = document.getElementById("success-message");
  const feedbackSubmitBtn = document.getElementById("feedback-submit-btn");

  successMessage.classList.remove("d-none");
  feedbackSubmitBtn.classList.remove("btn-primary");
  feedbackSubmitBtn.classList.add("btn-success");
  feedbackSubmitBtn.textContent = 'Feedback saved!';

  setTimeout(() => {
    successMessage.classList.add("d-none");
    feedbackSubmitBtn.classList.remove("btn-success");
    feedbackSubmitBtn.classList.add("btn-primary");
    feedbackSubmitBtn.textContent = 'Submit';
  }, 3000);
});