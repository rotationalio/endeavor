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

// Display charts on the Experiment Detail page after the DOM settles
document.body.addEventListener("htmx:afterSettle", function () {
  // Bar chart: "X: feedback metric name, Y: metric score"
  new Chart(document.getElementById("chartjs-bar"), {
    type: "bar",
    // TODO: currently using dummy data; fill with real data below:
    data: {
      labels: ["Valid Output", "Leaks Sensitive", "Is Readable", "Is Factual", "Is Correct Style", "Mean Helpfulness", "Median Helpfulness"],
      datasets: [{
        backgroundColor: "#293042",
        data: [1.0, 1.0, 0.75, 0.75, 0.62, 0.69, 0.75],
        barPercentage: 0.375,
        categoryPercentage: 0.5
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

  // Bar chart: "Readability Grade Level Distribution"
  new Chart(document.getElementById("chartjs-grade-level-distribution"), {
    type: "bar",
    data: {
      // FIXME: currently using dummy data; fill with real data below:
      labels: ["GL 7", "GL 8", "GL 9", "GL 10", "GL 11", "GL 12", "GL 13", "GL 14"],
      datasets: [{
        backgroundColor: "#aa5588",
        data: [3, 6, 9, 2, 0, 1, 8, 4]
      }]
    },
    options: {
      responsive: true,
      maintainAspectRatio: true,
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
            display: true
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

  // Bar chart: "Readability Ease Distribution"
  new Chart(document.getElementById("chartjs-readability-ease-distribution"), {
    type: "bar",
    data: {
      // FIXME: currently using dummy data; fill with real data below:
      labels: ["0-25", "25-50", "50-75", "75+"],
      datasets: [{
        backgroundColor: "#5566cc",
        data: [12, 5, 8, 15]
      }]
    },
    options: {
      responsive: true,
      maintainAspectRatio: true,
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
            display: true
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

  // Bar chart: "Mean Prompt-Response Coherence"
  new Chart(document.getElementById("chartjs-prompt-response-coherence"), {
    data: {
      datasets: [
        // Red-Yellow-Green Meter
        {
          type: "doughnut",
          backgroundColor: ["#dd0000", "#dddd00", "#00dd00"],
          data: [0.65, 0.15, 0.25] // TODO: set the "red/yellow/green" sizes
        },
        // Needle
        {
          type: "doughnut",
          backgroundColor: ["#00000000", "#000000", "#00000000"],
          // TODO: currently using dummy data; fill with real data below:
          data: [0.71, 0.05, 0.24]
        }
      ]
    },
    options: {
      responsive: true,
      maintainAspectRatio: true,
      legend: {
        display: false,
      },
      circumference: 3.14159,
      rotation: 3.14159
    }
  });

  // Bar chart: "Token Count vs Output Quality"
  new Chart(document.getElementById("chartjs-token-count-output-quality"), {
    type: "scatter",
    data: {
      // TODO: currently using dummy data; fill with real data below:
      datasets: [{
        backgroundColor: "#66aa44",
        data: [{
          x: 155,
          y: 0.4
        }, {
          x: 324,
          y: 0.7
        }, {
          x: 257,
          y: 0.85
        }, {
          x: 185,
          y: 0.55
        }, {
          x: 298,
          y: 0.68
        }, {
          x: 245,
          y: 0.78
        }, {
          x: 192,
          y: 0.83
        }, {
          x: 385,
          y: 0.35
        }]
      }]
    },
    options: {
      responsive: true,
      maintainAspectRatio: true,
      legend: {
        display: false,
      },
      scales: {
        xAxes: {
          type: "linear",
          position: "bottom"
        },
        yAxes: {
          type: "linear",
          position: "left"
        }
      }
    }
  });
});
