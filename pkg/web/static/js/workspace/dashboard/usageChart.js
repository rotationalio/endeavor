/* Code to manage ApexCharts */

const compactFormatter = new Intl.NumberFormat("en-US", {
  notation: "compact",
  maximumFractionDigits: 1,
});

const integerFormatter = new Intl.NumberFormat("en-US", {
  maximumFractionDigits: 0,
});

function formatUSD(value) {
  return `$${Number(value || 0).toFixed(2)}`;
}

function formatCompactCount(value) {
  return compactFormatter.format(Number(value || 0));
}

function formatExactCount(value) {
  return integerFormatter.format(Math.round(Number(value || 0)));
}

const METRIC_CONFIG = {
  api_cost: {
    label: "Est. Cost",
    formatAxis: formatUSD,
    formatTooltip: formatUSD,
  },
  total_tokens: {
    label: "Total Tokens",
    formatAxis: formatCompactCount,
    formatTooltip: formatExactCount,
  },
  input_tokens: {
    label: "Input Tokens",
    formatAxis: formatCompactCount,
    formatTooltip: formatExactCount,
  },
  output_tokens: {
    label: "Output Tokens",
    formatAxis: formatCompactCount,
    formatTooltip: formatExactCount,
  },
  generations: {
    label: "Generations",
    formatAxis: formatCompactCount,
    formatTooltip: formatExactCount,
  },
};

let chart = null;

function getPrimaryColor() {
  const value = getComputedStyle(document.documentElement)
    .getPropertyValue("--bs-primary")
    .trim();
  return value || "#3b7ddd";
}

const MONTH_ABBR = [
  "Jan.", "Feb.", "Mar.", "Apr.", "May", "Jun.",
  "Jul.", "Aug.", "Sep.", "Oct.", "Nov.", "Dec.",
];

function formatCategoryDate(value) {
  if (typeof value !== "string") return value;
  const match = value.match(/^(\d{4})-(\d{2})-(\d{2})/);
  if (!match) return value;
  const monthIndex = Number(match[2]) - 1;
  const day = Number(match[3]);
  return `${MONTH_ABBR[monthIndex]} ${day}`;
}

function parseUTCDate(dateStr) {
  const [year, month, day] = dateStr.split("-").map(Number);
  return new Date(Date.UTC(year, month - 1, day));
}

function formatISODateUTC(date) {
  return date.toISOString().slice(0, 10);
}

// TODO: Remove mock data fallback once /v2/dashboard/usage/activity returns database series.
function getSelectedDateCategories() {
  const now = new Date();
  let end = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()));
  let start = new Date(end);

  const period = document.querySelector('#usageRangeForm input[name="period"]:checked')?.value;
  if (period === "7") {
    start.setUTCDate(start.getUTCDate() - 6);
  } else if (period === "30") {
    start.setUTCDate(start.getUTCDate() - 29);
  } else if (period === "90") {
    start.setUTCDate(start.getUTCDate() - 89);
  } else if (period === "ytd") {
    start = new Date(Date.UTC(end.getUTCFullYear(), 0, 1));
  } else {
    const rangeInput = document.getElementById("usageCustomRange");
    const startAttr = rangeInput?.dataset.start;
    const endAttr = rangeInput?.dataset.end;
    if (startAttr && endAttr) {
      start = parseUTCDate(startAttr);
      end = parseUTCDate(endAttr);
    } else {
      start.setUTCDate(start.getUTCDate() - 29);
    }
  }

  const categories = [];
  const cursor = new Date(start);
  while (cursor <= end) {
    categories.push(formatISODateUTC(cursor));
    cursor.setUTCDate(cursor.getUTCDate() + 1);
  }
  return categories;
}

// TODO: Remove mock data fallback once /v2/dashboard/usage/activity returns database series.
function buildMockChartData(metric) {
  const categories = getSelectedDateCategories();
  const config = METRIC_CONFIG[metric] || METRIC_CONFIG.api_cost;

  const data = categories.map((_, index) => {
    // Combine a fixed sine wave with deterministic variation to produce varied mock values.
    const wave = Math.sin((index + 1) * 0.7) * 0.35 + 0.65;
    const bump = ((index * 17) % 11) / 25;
    const factor = wave + bump;

    switch (metric) {
      case "api_cost":
        return Number((2.5 + factor * 12).toFixed(2));
      case "total_tokens":
        return Math.round(25000 + factor * 120000);
      case "input_tokens":
        return Math.round(15000 + factor * 75000);
      case "output_tokens":
        return Math.round(10000 + factor * 45000);
      case "generations":
        return Math.round(60 + factor * 320);
      default:
        return Math.round(10 + factor * 50);
    }
  });

  return {
    name: metric,
    categories,
    series: [{ name: config.label, data }],
  };
}

function normalizeChartData(payload, fallbackMetric) {
  const chartPayload = Array.isArray(payload?.charts)
    ? payload.charts.find((c) => c?.name === fallbackMetric) || payload.charts[0]
    : payload;

  const metric = chartPayload?.name || fallbackMetric || "api_cost";
  const hasSeries = Array.isArray(chartPayload?.series) && chartPayload.series.length > 0;
  const hasCategories = Array.isArray(chartPayload?.categories) && chartPayload.categories.length > 0;

  if (hasSeries && hasCategories) {
    return {
      name: metric,
      series: chartPayload.series,
      categories: chartPayload.categories.map(formatCategoryDate),
    };
  }

  const mock = buildMockChartData(metric);
  return {
    ...mock,
    categories: mock.categories.map(formatCategoryDate),
  };
}

function buildChartOptions(chartData) {
  const config = METRIC_CONFIG[chartData.name] || METRIC_CONFIG.api_cost;

  return {
    chart: {
      type: "bar",
      height: 320,
      toolbar: { show: false },
      fontFamily: "inherit",
    },
    plotOptions: {
      bar: {
        borderRadius: 4,
        columnWidth: "25%",
      },
    },
    dataLabels: { enabled: false },
    colors: [getPrimaryColor()],
    series: chartData.series,
    xaxis: {
      categories: chartData.categories,
      tickAmount: 6,
      labels: {
        rotate: -45,
        hideOverlappingLabels: true,
      },
    },
    yaxis: {
      labels: {
        formatter: config.formatAxis,
      },
    },
    tooltip: {
      y: {
        formatter: config.formatTooltip,
      },
    },
    grid: {
      borderColor: "rgba(0, 0, 0, 0.08)",
      strokeDashArray: 4,
    },
    noData: {
      text: "No usage data available for this range.",
    },
  };
}

function renderUsageChart(container, chartData) {
  if (typeof window.ApexCharts !== "function") {
    console.error("ApexCharts is not available on window.");
    return;
  }

  const options = buildChartOptions(chartData);

  if (chart && chart.el === container) {
    chart.updateOptions(options, true, true);
    return;
  }

  if (chart) {
    chart.destroy();
    chart = null;
  }

  chart = new window.ApexCharts(container, options);
  chart.render();
}

// Destroys the ApexCharts instance and clears the module-level reference so a new
// chart can be rendered into the container after HTMX replaces it.
function destroyUsageChart() {
  if (!chart) return;
  chart.destroy();
  chart = null;
}

htmx.onLoad((content) => {
  const container = content.id === "usageChart"
    ? content
    : content.querySelector?.("#usageChart");
  if (!container) return;

  const dataEl = content.querySelector?.("#usageChartData") || document.getElementById("usageChartData");
  const selectedMetric = document.querySelector(
    '#usageChartMetricForm input[name="metric"]:checked',
  )?.value;

  try {
    const charts = dataEl?.textContent ? JSON.parse(dataEl.textContent) : null;
    const chartData = normalizeChartData({ charts }, selectedMetric);
    renderUsageChart(container, chartData);
  } catch (err) {
    console.error("Failed to parse usage activity chart data:", err);
  }
});

document.addEventListener("htmx:beforeCleanupElement", ({ detail: { elt } }) => {
  if (!chart) return;
  if (elt.id === "usageChart" || elt.contains?.(chart.el)) {
    destroyUsageChart();
  }
});
