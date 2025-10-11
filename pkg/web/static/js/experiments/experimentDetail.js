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

// A map of metric ULIDs to lists of the metric scores for that metric. The ULIDs
// can be found by metric type in the `computedMetricULIDs` object. Set the value
// using `SetGenerationScores(scores)` in the experiment detail template.
let generationScores = new Map();
function SetGenerationScores(scores) {
  generationScores = scores;
};

// A map of computed metric types to the metric's database ULID. These ULIDs are
// loaded during database migrations and will never change.
let computedMetricULIDs = {
  "grade-level": "01K753M3VEH2PHB3SHNVVCJN1N",
  "reading-ease": "01K753M3VHDBKXV4R400W7B3EY"
};

// Returns data formatted for the "chartjs-grade-level-distribution" chart; the
// keys are the integer (the rounded score) grade level and the values are the
// count of generations in that grade level.
function getGradeLevelDistributionData() {
  // Get the scores
  var gradeScores = generationScores[computedMetricULIDs["grade-level"]];

  // Count up the grade scores found for each integer grade level
  var sparseData = {};
  for (let i = 0; i < gradeScores.length; i++) {
    var grade = Math.floor(gradeScores[i]);
    if (sparseData[grade]) {
      sparseData[grade] = sparseData[grade] + 1;
    } else {
      sparseData[grade] = 1;
    };
  };

  // Ensure there are no grade integer gaps by filling 0's for any grade level
  // not found in the scores
  var sortedKeys = Object.keys(sparseData).sort((a, b) => a - b);
  var chartData = {};
  for (let i = parseInt(sortedKeys[0]); i <= parseInt(sortedKeys[sortedKeys.length - 1]); i++) {
    if (sparseData[i]) {
      chartData[i] = sparseData[i];
    } else {
      chartData[i] = 0;
    };
  };

  return chartData;
};

// Returns data formatted for the "chartjs-reading-ease-distribution" chart;
// the keys are the integer reading ease range and the values are the count of
// generations with reading ease scores in that range.
function readingEaseDistributionData() {
  // Get the scores
  var easeScores = generationScores[computedMetricULIDs["reading-ease"]];

  // Count up the grade scores found for each integer grade level
  var chartData = { "to 25": 0, "25-50": 0, "50-75": 0, "75+": 0 };
  for (let i = 0; i < easeScores.length; i++) {
    switch (Math.ceil(easeScores[i] / 25)) {
      case -1, 0, 1:
        chartData["to 25"] += 1;
        break;
      case 2:
        chartData["25-50"] += 1;
        break;
      case 3:
        chartData["50-75"] += 1;
        break;
      case 4:
        chartData["75+"] += 1;
        break;
      default:
        console.error("score problem (score, category)", easeScores[i], Math.ceil(easeScores[i] / 25))
        break;
    }
  };

  return chartData;
};

// Display charts on the Experiment Detail page after the DOM settles
let areChartsInitialized = false;
document.body.addEventListener("htmx:afterSettle", function () {
  // Execute this function only once
  if (areChartsInitialized) return;
  areChartsInitialized = true;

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
  var gradeLevelData = getGradeLevelDistributionData();
  new Chart(document.getElementById("chartjs-grade-level-distribution"), {
    type: "bar",
    data: {
      labels: Object.keys(gradeLevelData),
      datasets: [{
        backgroundColor: "#aa5588",
        data: Object.values(gradeLevelData)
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
            display: true,
            stepSize: 1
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
  var readingEaseData = readingEaseDistributionData();
  new Chart(document.getElementById("chartjs-reading-ease-distribution"), {
    type: "bar",
    data: {
      labels: Object.keys(readingEaseData),
      datasets: [{
        backgroundColor: "#5566cc",
        data: Object.values(readingEaseData)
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
            display: true,
            stepSize: 1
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
