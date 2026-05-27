import { initializeSelect2 } from "../../ui/select2.js";

// Initialize Select2
htmx.onLoad((content) => {
  initializeSelect2(content);
})

// Initialize Quill editor. This is a workaround for theme switch re-initialization issue per the AppStack documentation.
let isQuillInitialized = false;
let editor;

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

  editor = new Quill("#quill-editor", {
    theme: "snow",
    modules: {
      toolbar: toolbarOptions
    },
    placeholder: "Add a comment...",
    bounds: "#quill-editor"
  })
  editor.root.style.minHeight = "100px";
})

document.body.addEventListener("htmx:configRequest", function (e) {
  if (e.detail.target.id === "comment-form") {
    const form = e.detail.parameters;
    const commentInput = document.getElementById("comment-input");
    if (commentInput) {
      form.content = editor.root.innerHTML;
    }
  }
});

document.body.addEventListener("htmx:afterRequest", function (e) {
  if (e.detail.target.id === "comment-form" && e.detail.successful) {
    editor.root.innerHTML = "";
  }
});

// Returns data formatted for the "chartjs-grade-level-distribution" chart; the
// keys are the integer (the rounded score) grade level and the values are the
// count of generations in that grade level.
function getGradeLevelDistributionData(data) {
  // Get the scores
  const gradeScores = data["grade-level"];

  // Count up the grade scores found for each integer grade level
  const sparseData = {};
  for (let i = 0; i < gradeScores.length; i++) {
    const grade = Math.floor(gradeScores[i]);
    if (sparseData[grade]) {
      sparseData[grade] = sparseData[grade] + 1;
    } else {
      sparseData[grade] = 1;
    };
  };

  // Ensure there are no grade integer gaps by filling 0's for any grade level
  // not found in the scores
  const sortedKeys = Object.keys(sparseData).sort((a, b) => a - b);
  const chartData = {};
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
function readingEaseDistributionData(data) {
  // Get the scores
  const easeScores = data["reading-ease"];

  // Initialize the reading ease buckets
  const buckets = ["Very Difficult (0-30)", "Difficult (31-60)", "Easy (61-90)", "Very Easy (91+)"];
  const thresholds = [30, 60, 90, 100];
  const chartData = {}
  for (let i = 0; i < buckets.length; i++) {
    chartData[buckets[i]] = 0;
  };

  // Count up the scores in each bucket
  for (let i = 0; i < easeScores.length; i++) {
    const score = easeScores[i];
    for (let j = 0; j < thresholds.length; j++) {
      if (score <= thresholds[j] || j == thresholds.length - 1) {
        chartData[buckets[j]] = chartData[buckets[j]] + 1;
        break;
      };
    }
  };

  return chartData;
};

// Returns data formatted for the "chartjs-prompt-response-coherence" chart;
// the returned value is a 3-element array that positions the meter needle at
// the mean prompt-response coherence for the set of generations.
function meanPromptResponseCoherence(data) {
  // Get the scores
  const prScores = data["pr-coherence"];

  // Determine the mean
  const sum = prScores.reduce((accumulator, currentValue) => accumulator + currentValue, 0)
  const mean = sum / prScores.length

  // The needle is pointing at the mean
  const chartData = [mean, 0.05, 1 - mean]

  return chartData;
};

// Returns data formatted for the "chartjs-token-count-output-quality" chart;
// the returned value is an array of x/y positions where x are the token counts
// and y are the prompt-response coherence scores.
function tokenCountOutputQualityData(data) {
  // Get the scores
  const prScores = data["pr-coherence"];
  const tokenCounts = data["token-count"];

  // Gather the scatterplot data
  const chartData = [];
  for (let i = 0; i < prScores.length; i++) {
    chartData.push({
      x: tokenCounts[i],
      y: prScores[i]
    });
  }

  return chartData;
};

// Display charts on the Experiment Detail page after the DOM settles
let areChartsInitialized = false;
document.body.addEventListener("htmx:afterSettle", function (event) {
  // Only run when we want to update the charts with new scores
  if (event.detail.target.id != 'score-data-container') return;

  // Execute this function only once
  if (areChartsInitialized) return;
  areChartsInitialized = true;

  // Load the scores
  const scores = JSON.parse(event.detail.target.textContent)["scores"];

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
  const gradeLevelData = getGradeLevelDistributionData(scores);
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
          scaleLabel: {
            display: true,
            labelString: 'Generations'
          },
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
          scaleLabel: {
            display: true,
            labelString: 'U.S. Grade Level'
          },
          stacked: false,
          gridLines: {
            display: false
          }
        }]
      }
    }
  });

  // Bar chart: "Readability Ease Distribution"
  const readingEaseData = readingEaseDistributionData(scores);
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
          scaleLabel: {
            display: true,
            labelString: 'Generations'
          },
          gridLines: {
            display: false
          },
          stacked: false,
          ticks: {
            display: true,
            stepSize: 1,
          }
        }],
        xAxes: [{
          scaleLabel: {
            display: true,
            labelString: 'Reading Ease',
          },
          stacked: false,
          gridLines: {
            display: false
          },
          ticks: {
            maxRotation: 0
          }
        }]
      }
    }
  });

  // Bar chart: "Mean Prompt-Response Coherence"
  const prData = meanPromptResponseCoherence(scores);
  new Chart(document.getElementById("chartjs-prompt-response-coherence"), {
    data: {
      datasets: [
        // Red-Yellow-Green Meter
        {
          type: "doughnut",
          backgroundColor: ["#dd0000", "#dddd00", "#00dd00"],
          // Red to 60%, Yellow 60-80%, Green above 80%
          data: [0.60, 0.2, 0.2],
        },
        // Needle
        {
          type: "doughnut",
          backgroundColor: ["#00000000", "#000000", "#00000000"],
          data: prData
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
  const tcoqData = tokenCountOutputQualityData(scores);
  new Chart(document.getElementById("chartjs-token-count-output-quality"), {
    type: "scatter",
    data: {
      datasets: [{
        backgroundColor: "#66aa44",
        data: tcoqData
      }]
    },
    options: {
      legend: {
        display: false,
      },
      scales: {
        // Token Count
        x: {
          type: "linear",
          position: "bottom"
        },
        // PR-Coherence
        y: {
          type: "linear",
          position: "left"
        }
      }
    }
  });
});
