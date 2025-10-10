// Initialize Quill editor. This is a workaround for theme switch re-initialization issue per the AppStack documentation.
let isQuillInitialized = false;
document.addEventListener("DOMContentLoaded", (e) => {
  if (isQuillInitialized) return;

  isQuillInitialized = true;

  const toolbarOptions = [
    [{ 'header': [1, 2, 3, 4, 5, 6, false] }],
    ['bold', 'italic', 'underline', 'strike'],
    ['blockquote', 'code-block'],
    ['link'],
    [{ 'list': 'ordered' }, { 'list': 'bullet' }, { 'list': 'check' }],
    [{ 'indent': '-1' }, { 'indent': '+1' }],
    ['clean']
  ];

  const editor = new Quill("#quill-editor", {
    theme: "snow",
    modules: {
      toolbar: toolbarOptions
    },
    placeholder: "Add a comment...",
  })
})

// Display charts after the DOM settles
document.body.addEventListener("htmx:afterSettle", function () {
  // Display "chartjs-bar" chart with user-feedback metrics
  new Chart(document.getElementById("chartjs-bar"), {
    type: "bar",
    // TODO: currently using dummy data; fill with real data below:
    data: {
      labels: ["Valid Output", "Leaks Sensitive", "Is Readable", "Is Factual", "Is Correct Style", "Mean Helpfulness", "Median Helpfulness"],
      datasets: [{
        backgroundColor: "#293042",
        data: [1.0, 1.0, 0.75, 0.75, 0.62, 0.69, 0.75],
        barPercentage: .375,
        categoryPercentage: .5
      }]
    },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      legend: {
        display: false,
      },
      scales: {
        yAxes: [{
          gridLines: {
            display: false
          },
          stacked: false,
          ticks: {
            display: false
          }
        }],
        xAxes: [{
          stacked: false,
          gridLines: {
            display: false
          }
        }]
      }
    }
  });
});
