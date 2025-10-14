import { formValidation, initializeSelect2 } from "../main.js";

// Initialize jQuery form validator and select2 for the modal forms.
function validateForm(form) {
  formValidation(form);
  initializeSelect2();
}

const metricForm = "addMetricForm";
const addMetricBttn = document.getElementById("addMetricBttn");
addMetricBttn?.addEventListener("click", () => {
  validateForm(metricForm);
});

const testCaseForm = "createTestCaseForm"
const addTestCaseBttn = document.getElementById("addTestCaseBttn");
addTestCaseBttn?.addEventListener("click", () => {
  validateForm(testCaseForm);
});

document.body.addEventListener("htmx:afterRequest", (e) => {
  // Initialize the experiments table.
  if (e.detail.requestConfig.verb === "get" && e.detail.target.id === "experiments") {
    new DataTable("#experiments-table", {
      destroy: true, // Destroy the table before initializing it again.
      responsive: true,
      searching: false,
      lengthMenu: [5, 10, 20, 50, 100],
      order: [[3, "desc"]],
      layout: {
        topStart: null,
        bottom: "info",
        bottomStart: "pageLength",
        bottomEnd: "paging",
      },
    })
  }

  // Initialize the test cases table.
  if (e.detail.requestConfig.verb === "get" && e.detail.target.id === "testCases") {
    new DataTable("#testCases-table", {
      destroy: true, // Destroy the table before initializing it again.
      // responsive: true,
      searching: false,
      lengthMenu: [5, 10, 20, 50, 100],
      order: [[2, "desc"]],
      layout: {
        topStart: null,
        bottom: "info",
        bottomStart: "pageLength",
        bottomEnd: "paging",
      },
    })
  }


  // Keep modal open if the data-stayopen attribute is set to true.
  const stayopen = document.querySelector('[data-stayopen="true"]');
  if (stayopen) {
    return;
  }

 // Get the modal that contains the form.
 const deleteModal = e.detail.target.id === 'deleteModalContent';
 const openModal = document.querySelector('.modal.show');

 // Close the modal if the request is successful.
 if ((e.detail.requestConfig.verb === 'delete' || e.detail.requestConfig.verb === 'put' || e.detail.requestConfig.verb === 'post') && e.detail.successful && (deleteModal || openModal)) {
   const closeModal = deleteModal ? document.getElementById('deleteModal') : openModal;
   if (closeModal) {
     const modalInstance = bootstrap.Modal.getInstance(closeModal);
     if (modalInstance) {
       modalInstance.hide();

       // Reset the form.
       const form = e.detail.target.closest('form');
       if (form) {
         form.reset();
       }
     }
   }
 }
});