# Design System (AppStack)

This app is styled with the **AppStack** Bootstrap 5 theme shipped as compiled
assets in this repo (`appstack.css` + `app.js`). Those files provide styles and
behavior only — **not** usage guidance.

This document is the source of truth for how to compose UI. Follow it exactly.
Do not invent component looks by stacking Bootstrap utilities when a theme
class already exists in `appstack.css`.

## Assets in this repo

| Asset | Role |
| --- | --- |
| `pkg/web/static/css/appstack.css` | Compiled theme. Confirms a class is available. Does **not** define markup patterns. |
| `pkg/web/static/js/appstack/app.js` | Minified theme JS (Bootstrap, sidebar, optional plugins). |
| `pkg/web/static/css/style.css` | Endeavor-local extensions (LLM I/O, dropzones, attachments, selectable media, status animations). Prefer adding shared chrome here over one-off utilities. |

If a class is not listed here, do not assume a utility combo is an acceptable
substitute. Prefer an existing listed variant, or ask before introducing a new
pattern.

## Core rules

1. **Predetermined variants only** for badges, buttons, alerts, stats, tabs, and
   progress sizes listed below.
2. **No restyling with utilities.** Do not fake theme variants using
   `border-*`, `bg-*-subtle`, `text-*`, `rounded-*`, opacity, or inline styles.
3. **Semantic theme colors only:** prefer `primary`, `secondary`, `success`,
   `danger`, `warning`, `info`. `light` / `dark` exist in Bootstrap/AppStack but
   are rarely the right choice for product chrome — `light` especially can look
   too close to page/card surfaces. No hard-coded hex for component chrome.
4. **Color mode:** the AppStack shell uses `data-bs-theme="light"`. Do not add
   dark-mode UI unless explicitly requested.
5. **Utilities are for layout/spacing** (`d-flex`, `mb-3`, `col-*`, `text-end`),
   not for reinventing component appearance.
6. **Icons:** use **Font Awesome** (`fas` / `far` / `fa-fw`). Do **not** use
   Lucide (`data-lucide`) in templates — Lucide does not initialize reliably
   when markup is rendered via HTMX partials.
7. **Responsive layouts required.** Use Bootstrap breakpoints so UI reflows from
   narrow mobile through desktop (for example `col-12 col-sm-6 col-xl` for
   metric tiles). Do not ship desktop-only grids that merely squeeze on small
   screens.
8. **Accessibility:** prefer semantic HTML; add ARIA only when the native
   element does not already expose the right role or name. See the frontend
   style rule for the standing checklist.
9. **Fit, don’t force.** Prefer predetermined variants in this document first.
   If nothing close exists, Bootstrap utilities/components may be used for
   layout and reasonable composition. Do not break these rules (fake component
   variants, Lucide in HTMX, ignore a11y/responsive, one-off CSS) just to
   pixel-match a mock. Ask before inventing a new recurring visual variant.

## Theme foundations

| Token | Value / notes |
| --- | --- |
| Font | Poppins (300 / 400 / 500) |
| Primary | `#3F80EA` |
| Success | `#4BBF73` |
| Danger | `#d9534f` |
| Warning | `#E5A54B` |
| Info | `#1F9BCF` |
| Secondary | `#495057` |
| Body background | light gray page canvas; cards on white / secondary surface |

Color mode & shell (on `<html>` when using the AppStack layout):

```html
<html
  data-bs-theme="light"
  data-layout="fluid"
  data-sidebar-theme="dark"
  data-sidebar-position="left"
  data-sidebar-behavior="sticky"
>
```

Typical shell structure:

```html
<div class="wrapper">
  <nav id="sidebar" class="sidebar">...</nav>
  <div class="main">
    <nav class="navbar navbar-expand navbar-bg">...</nav>
    <main class="content">
      <div class="container-fluid p-0">...</div>
    </main>
  </div>
</div>
```

Studio and Workspace layouts also host global HTMX modal shells
(`#editModal`, `#deleteModal`) whose content is swapped in from partials.

---

## Badges

Use **only** these class combinations.

`{color}` ∈ `primary` | `secondary` | `success` | `danger` | `warning` | `info`

| Look | Classes |
| --- | --- |
| Solid | `badge bg-{color}` |
| Solid pill | `badge rounded-pill bg-{color}` |
| Subtle | `badge badge-subtle-{color}` |
| Subtle pill | `badge rounded-pill badge-subtle-{color}` |
| Sidebar nav only | `badge badge-sidebar-primary` or `badge badge-sidebar-secondary` |

### When to use which

- **Subtle** — default for status chips in tables, lists, and KPI deltas.
- **Solid** — strong emphasis or numeric counts.
- **Pill** — only when a pill shape is desired; don’t invent other radii.
- **Status chips** — prefer subtle + `text-uppercase`; color comes from server
  helpers (for example `.Status.Color` / `.Status.BadgeColor`), not ad-hoc
  utilities.

### Do

```html
<span class="badge badge-subtle-success">Active</span>
<span class="badge badge-subtle-warning">Inactive</span>
<span class="badge badge-subtle-danger">Deleted</span>

<span class="badge bg-primary">3</span>
<span class="badge rounded-pill bg-danger">99+</span>

<span class="badge badge-subtle-success me-2">+5.35%</span>
<span class="badge badge-subtle-info text-uppercase">DRAFT</span>
```

### Don’t

```html
<!-- ❌ Faking subtle badges with Bootstrap utilities -->
<span class="badge border border-success-subtle bg-success-subtle text-success">Active</span>
<span class="badge bg-success bg-opacity-10 text-success">Active</span>

<!-- ❌ Custom radius / padding instead of rounded-pill -->
<span class="badge bg-primary rounded-5 px-3">New</span>

<!-- ❌ Inline or one-off CSS for badge colors -->
<span class="badge" style="background:#d1e7dd;color:#0f5132">Active</span>
```

Spacing utilities like `me-2` next to a badge are fine. Appearance utilities
that change color, border, background, or radius are not.

---

## Buttons

| Variant | Classes |
| --- | --- |
| Solid | `btn btn-{color}` |
| Outline | `btn btn-outline-{color}` |
| Link-styled | `btn btn-link` (optionally with size/color utilities) |
| Pill | `btn btn-pill btn-{color}` (or with outline) |
| Square | `btn btn-square btn-{color}` |
| Sizes | `btn-sm` / default / `btn-lg` |
| Social | `btn btn-facebook`, `btn-twitter`, `btn-google`, `btn-github`, … |

Keep the correct HTML element; style with button classes:

- **Action that isn’t navigation** → `<button>` (use `btn btn-link` when it
  should look like a text link).
- **Navigation** → `<a href="...">` (use `btn btn-{color}` / outline when it
  should look like a button).

```html
<!-- ✅ -->
<button type="button" class="btn btn-primary">Save</button>
<button type="button" class="btn btn-outline-secondary">Cancel</button>
<button type="button" class="btn btn-pill btn-success">Approve</button>

<!-- ✅ Button that should look like a link -->
<button type="button" class="btn btn-link btn-sm p-0">Show more</button>

<!-- ✅ Link that should look like a button -->
<a href="/tasks/new" class="btn btn-primary">Create task</a>

<!-- ✅ Ghost icon control (copy / icon-only) -->
<button type="button" class="btn btn-outline-secondary border-0" aria-label="Copy">
  <i class="fas fa-fw fa-copy" aria-hidden="true"></i>
</button>

<!-- ❌ -->
<button type="button" class="btn btn-primary rounded-pill border-0 shadow-sm">Approve</button>
```

Primary page actions belong in the entity header or form footer. Destructive
actions use `btn-outline-danger` / danger-styled dropdown items, not custom red
utilities.

---

## Alerts

AppStack alerts require the inner structure below. Do not use a bare text node
inside `.alert`, and do not restyle alerts with border/background utilities.

| Variant | Classes |
| --- | --- |
| Default | `alert alert-{color}` |
| Outline | add `alert-outline` |
| Outline + colored border | add `alert-outline-coloured` |
| Dismissible | add `alert-dismissible` + `button.btn-close` |

Required children:

- `.alert-message` — wraps the text (always).
- `.alert-icon` — optional, before the message (Font Awesome).

Shared partial: `components/alerts.html` → `alert_message`.

```html
{{ template "alert_message" dict
  "class" "alert-info alert-outline"
  "icon" "fas fa-fw fa-info-circle"
  "msg" "Helpful explainer copy."
}}
```

```html
<!-- ✅ -->
<div class="alert alert-success alert-dismissible" role="alert">
  <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
  <div class="alert-icon">
    <i class="far fa-fw fa-bell"></i>
  </div>
  <div class="alert-message">
    <strong>Saved.</strong> Your changes were stored.
  </div>
</div>

<!-- ❌ -->
<div class="alert alert-success border border-success text-success bg-white">
  Saved.
</div>
```

### Compact transactional errors (exception)

Ephemeral form/run failures that must stay in the DOM and be re-shown by JS may
use a compact solid banner. Dismissible is optional — choose based on UX:

- **Prefer non-dismissible** (or JS-only hide that can reappear) when the user
  can move across sections and might miss a failure (for example experiment
  draft Run errors).
- **Prefer dismissible** for short-lived banners where retaining the message
  is not required.
- If unsure whether an error should be dismissible, **ask before deciding**.
- Do not use `data-bs-dismiss="alert"` when the markup must remain available to
  show again on the next failure.

```html
<div class="alert bg-danger text-white rounded-3 d-flex align-items-center gap-2 py-2 px-3 mb-0" role="alert">
  <i class="fa-solid fa-circle-exclamation flex-shrink-0" aria-hidden="true"></i>
  <p class="fw-semibold mb-0 flex-grow-1" data-error></p>
  <!-- optional close control; omit when the error must stay visible -->
  <button type="button" class="btn btn-link text-white text-decoration-none p-0 border-0" aria-label="Close">
    <i class="fa-solid fa-xmark fa-lg" aria-hidden="true"></i>
  </button>
</div>
```

Use this only for JS-toggled transactional errors (for example experiment Run
failures). Prefer the standard outline alert for page/section messaging.

Empty states often reuse outline alerts with a CTA beside or below the message.

---

## Cards

```html
<div class="card">
  <div class="card-header">
    <h5 class="card-title mb-0">Title</h5>
    <!-- optional -->
    <h6 class="card-subtitle text-muted">Subtitle</h6>
  </div>
  <div class="card-body">...</div>
</div>
```

Common patterns:

| Pattern | Classes / structure |
| --- | --- |
| Equal-height in a row | column `d-flex` + `card flex-fill` |
| Header menu | `.card-actions.float-end` + dropdown |
| Welcome / illustration card | `card illustration` with `.illustration-text` / `.illustration-img` |
| Table inside card | `table card-table` (flush with card edges) |
| Section title in body | `h3.card-title` (often uppercase section labels in Studio) |

Do not replace cards with custom bordered boxes or heavy shadow utility stacks.

### Entity detail header

For task / experiment / release detail pages:

```html
<div class="card mb-4">
  <div class="card-header">
    <div class="card-actions float-end">
      <!-- row-actions dropdown -->
    </div>
    <div class="d-flex align-items-center gap-2">
      <h1 class="card-title fs-3 mb-0">Entity name</h1>
      <span class="badge badge-subtle-success text-uppercase">Active</span>
    </div>
  </div>
  <div class="card-body">
    <p class="fs-4">Description</p>
    <!-- metadata row: calendar icon + timestamp -->
  </div>
</div>
```

Draft entities may place the status badge + `h1` above the first card instead of
inside `card-header`.

### Row actions dropdown

```html
<div class="card-actions float-end">
  <div class="dropdown position-relative">
    <a href="#" data-bs-toggle="dropdown" data-bs-display="static" aria-label="Actions">
      <i class="align-middle fas fa-fw fa-ellipsis-h"></i>
    </a>
    <div class="dropdown-menu dropdown-menu-end">
      <button class="dropdown-item" type="button"
        hx-get="/v2/resource/ID/edit"
        data-bs-toggle="modal" data-bs-target="#editModal"
        hx-target="#editModalContent">
        <i class="align-middle far fa-fw fa-edit"></i>
        <span class="align-middle">Edit</span>
      </button>
      <button class="dropdown-item" type="button"
        hx-get="/v2/resource/ID/delete"
        data-bs-toggle="modal" data-bs-target="#deleteModal"
        hx-target="#deleteModalContent">
        <i class="align-middle far fa-fw fa-trash-alt text-danger"></i>
        <span class="align-middle">Delete</span>
      </button>
    </div>
  </div>
</div>
```

---

## Stats / KPI icon wells

```html
<div class="stat">
  <i class="align-middle fas fa-fw fa-dollar-sign text-primary"></i>
</div>

<!-- smaller -->
<div class="stat stat-sm">...</div>
```

Use for metric cards. Do not build circular icon containers with `rounded-circle`,
padding, and background utilities.

### Metric tiles (Studio/Workspace)

Usage and management KPIs use a bordered tile with copy on the left and a
`.stat` well on the right:

```html
<div class="row g-4">
  <div class="col-12 col-sm-6 col-xl">
    <div class="border p-3 h-100">
      <div class="d-flex align-items-start">
        <div class="flex-grow-1">
          <span class="text-muted">Label</span>
          <h3 class="h2 mb-0">42</h3>
          <!-- or a status badge for non-numeric KPIs -->
        </div>
        <div class="d-inline-block ms-3">
          <div class="stat">
            <i class="align-middle fas fa-fw fa-flask text-primary"></i>
          </div>
        </div>
      </div>
    </div>
  </div>
</div>
```

Pair deltas with subtle badges:

```html
<span class="badge badge-subtle-success me-2">+5.35%</span>
<span class="text-muted">Since last week</span>
```

---

## Tabs

Pick **one** tab pattern per page. Do not mix underline, pills, and classic tabs
on the same screen.

### 1. Classic tabs (default AppStack)

```html
<div class="tab">
  <ul class="nav nav-tabs" role="tablist">...</ul>
  <div class="tab-content">...</div>
</div>
```

Optional accent: `tab tab-primary` (and other theme colors). Vertical: add
`tab-vertical`. Do not hand-style active tab colors with utilities.

Content review panes (for example generation Prompt / Output / Metrics) may use
`nav nav-tabs` without a colored `tab-*` accent.

### 2. Wizard / form section tabs

Use underline tabs for multi-section editors (experiment draft):

```html
<div class="tab">
  <ul class="nav nav-underline" role="tablist">...</ul>
  <div class="tab-content shadow-none px-0">...</div>
</div>
```

Inactive/active underline colors are handled in `style.css` via theme tokens —
do not override with per-view utilities.

### 3. Section pills

Use filled pills for top-level page sections (task Experimentation /
Deployment / Sandbox):

```html
<div class="tab">
  <ul class="nav nav-pills nav-fill mb-3 border rounded" role="tablist">...</ul>
  <div class="tab-content bg-transparent p-0 shadow-none">...</div>
</div>
```

---

## Forms

- Label: `form-label` (Studio forms typically add `fw-semibold`)
- Required marker: `<span class="text-danger">*</span>` inside the label
- Controls: `form-control`, `form-select`, `form-check`
- Group spacing: wrap fields in `mb-3` (or `mb-4` for major draft sections)
- Sizes: `form-control-sm` / `form-control-lg`
- Prefer plugins already wired for this app (e.g. Select2, Quill, validation)
  instead of adding alternate libraries for the same job.
- Select2: `class="… select2"` + `data-toggle="select2"`
- Info tooltips next to labels: Font Awesome `fa-info-circle` +
  `data-bs-toggle="tooltip"`

### Autosave / HTMX forms

Debounced PATCH autosave is used on the **experiment draft** form. Treat that
markup as a reference when building other autosave forms — do not add autosave
to ordinary submit forms by default.

```html
<form
  hx-patch="/v2/experiments/{{ .ID }}"
  hx-trigger="input delay:1s, change delay:1s"
  hx-ext="form-json"
  hx-swap="none"
>
```

Use `hx-disabled-elt="this"` (or a submit button selector) on actions that must
not double-submit. Prefer stable element IDs when responses use `hx-swap-oob`.

---

## Modals

Global shells (`#editModal`, `#deleteModal`) live in the layout. Feature pages
load content with HTMX:

```html
<button
  type="button"
  class="dropdown-item"
  hx-get="/v2/resource/ID/edit"
  data-bs-toggle="modal"
  data-bs-target="#editModal"
  hx-target="#editModalContent"
>
```

**Sizing:** default `modal-dialog` is fine. Use `modal-lg` / `modal-sm` only when
the content needs more or less room on screen — size is content-dependent, not a
fixed product rule. Sensitive flows may set `data-bs-backdrop="static"`.

Feature-specific modals (deploy, add test cases, golden example, etc.) follow the
same structure: shell in the template, body filled statically or via HTMX.

---

## Progress

```html
<div class="progress progress-sm">
  <div class="progress-bar bg-success" role="progressbar" style="width: 65%"></div>
</div>
```

Sizes: default, `progress-sm`, `progress-lg`. Color the bar with `bg-{color}`.
Do not set arbitrary bar heights with inline CSS beyond width percentage.

---

## Typography

- Content page titles often use `h1` + `h3` sizing: `class="h3 mb-3"`.
- Entity titles in card headers: `h1.card-title.fs-3 mb-0`.
- Section headings inside cards: `h3.card-title` or `h2.h4`.
- Muted supporting copy: `text-muted`, `small`.
- Semantic color: `text-primary`, `text-success`, `text-danger`, etc.
- Do not introduce new font families or custom heading scales.

---

## Breadcrumbs

Use the Studio breadcrumb partial on detail routes (task, experiment, generation,
release):

```html
<nav style="--bs-breadcrumb-divider: '»';" aria-label="breadcrumb">
  <ol class="breadcrumb">
    <li class="breadcrumb-item"><a href="...">Agent</a></li>
    <li class="breadcrumb-item active">Current</li>
  </ol>
</nav>
```

Custom divider via `--bs-breadcrumb-divider` is allowed. Do not invent alternate
breadcrumb chrome.

Reference: `pkg/web/templates/studio/components/breadcrumbs.html`.

---

## Status chips & live polling

Status is a subtle badge, usually `text-uppercase`, colored by server helpers.

When status changes asynchronously, poll a minimal fragment and update the badge
(and related alerts/menus) with `hx-swap-oob`:

```html
<div
  id="experiment-status-poll-{{ .ID }}"
  hx-get="/v2/experiments/{{ .ID }}/status"
  hx-trigger="every 2s"
  hx-swap="outerHTML"
></div>

<span
  id="experiment-status-{{ .ID }}"
  class="text-uppercase badge badge-subtle-{{ .Status.Color }}"
  hx-swap-oob="outerHTML"
>
  {{ .Status }}
</span>
```

In-progress alerts use outline info/danger alerts with a spinning FA icon when
appropriate (`fa-spinner fa-spin`). Keep poller element IDs stable.

---

## Tables & lists

- Wrap tables in a card; put the section title and toolbar in `card-body`.
- Use `.table-description` on description cells to wrap long text at a maximum
  width of `50ch`, including when users expand a preview.
- Apply `.table-compact` to a column header when every row has a placeholder.
  This keeps the heading and sort icon together while leaving room for other columns.
- Give DataTables a stable `id` (for example `experiments-table`,
  `testCases-table`) when the table has rows to display.
- **Empty collections:** render an outline alert empty state (often with a
  create CTA), **not** bare text and **not** an empty DataTable. Do not
  initialize DataTables when there is no data — users should never see
  DataTables errors for an empty list.
- Master–detail indexes (test cases, experiments, evaluations): narrow task list
  column (`list-group-item list-group-item-action`) + HTMX swap into the main
  pane.

Test-case version child rows use Endeavor classes in `style.css`
(`.tc-versions-toggle`, `.tc-versions-control`, `.tc-versions-row`). Reuse those
instead of inventing a new expand pattern.

---

## Empty & loading states

**Empty:** outline alert (`alert-{color} alert-outline`) with icon + message;
add a primary CTA when the user can create the missing resource.

**Loading (HTMX placeholders):**

```html
<div class="text-center py-5">
  <div class="spinner-border text-primary" role="status">
    <span class="visually-hidden">Loading...</span>
  </div>
</div>
```

---

## Timestamps

Use shared partials — do not hand-roll date formatting in templates:

| Partial | Use |
| --- | --- |
| `timestamp` | Absolute local time via `data-local` on `<time>` |
| `humanized_timestamp` | Relative “moment” text in lists/tables |

Detail metadata often pairs a calendar icon with `timestamp`:

```html
<i class="align-middle far fa-fw fa-calendar" data-bs-toggle="tooltip" title="Created Date"></i>
{{ template "timestamp" .Created }}
```

---

## LLM / prompt display

| Piece | Pattern |
| --- | --- |
| Prompt / output body | `.llm-io` (and `.chroma-pre` when syntax-highlighted) |
| Sandbox / test output | `.test-output-results` wrapping `.llm-io` |
| Role chrome | `badge badge-subtle-secondary` + FA role icon + muted uppercase label |
| System role gear | FA gear with `.outline-icon` when an outlined look is needed |
| Copy control | `btn btn-outline-secondary border-0` + `fa-copy` |

Do not set one-off inline padding/font styles on prompt blocks — extend
`style.css` if spacing needs a shared modifier.

### Attachments

Generation attachments use the Endeavor grid in `style.css`:

- `.generation-attachments` — review tab grid
- `.generation-attachments-compact` — denser prompt-tab grid
- `.generation-attachment-card` — file name, preview and download action

Render `{{ template "media-preview" . }}` with an API media item. The shared
`.media-preview` uses `--attachment-preview-size` from its container. Images load
when visible and open in GLightbox. Other files use their MIME icon. Load the
GLightbox assets on the page and import `ui/mediaPreview.js` from its entry point.
Keep download and selection controls in the calling template.

For compact table rows, use `.media-context-preview` to clamp input text to two
lines and `.media-summary` for the first file and MIME type. The `.media-popover`
shows the remaining files as plain text, one per line.

---

## Uploads & selectable media

**Dropzone:**

```html
<div class="file-dropzone media-dropzone text-center p-4 rounded">
  <i class="align-middle fas fa-fw fa-upload fs-1"></i>
  <p class="mb-0">Drop files here or click to upload</p>
</div>
```

Invalid state: add `file-dropzone-danger`.

**Selectable media tiles** use `.media-tile` with a visible `.form-check-input.fs-3`.
Hovering over the checkbox sets its border to `var(--bs-primary)`.
The checked state highlights the border and text while keeping the background unchanged. Wrap
the checkbox, truncated name and MIME type in a label. Give the name a full
tooltip and keep the preview outside the label so opening it preserves selection.

---

## Icons

Use Font Awesome with `fa-fw` for alignment:

```html
<i class="fas fa-fw fa-flask"></i>
<i class="far fa-fw fa-edit"></i>
```

Common conventions:

- Row menu trigger: `fa-ellipsis-h`
- Edit: `far fa-edit`
- Delete: `far fa-trash-alt text-danger` (danger color on the icon only)
- Spinners: `fa-spinner fa-spin`
- Calendar metadata: `far fa-calendar`

Do **not** use `data-lucide="..."` in new or HTMX-rendered markup. Lucide icons
do not reliably initialize after partial swaps.

---

## Agent checklist

Before shipping UI:

1. Does this file list an allowed variant for this component? Use it.
2. Am I combining `badge` / `btn` / `alert` with extra `border-*`,
   `bg-*-subtle`, `text-*`, or radius utilities to fake a look? → Stop.
3. For alerts: is content wrapped in `.alert-message` (or the documented
   transactional-error exception)?
4. For KPI icons: am I using `.stat` (inside a metric tile when needed) instead
   of a custom circle?
5. Am I using Font Awesome — not Lucide — especially in HTMX partials?
6. Did I reuse an existing tab / modal / empty-state / row-actions pattern
   instead of inventing a new one?
7. Does this work at ~375px width and on desktop (stack then split; no critical
   actions trapped in horizontal scroll)?
8. Do icon-only controls have accessible names? Are decorative icons
   `aria-hidden="true"`? Did I avoid redundant ARIA on correct semantic
   elements?
9. If nothing in this file is a close match, am I using Bootstrap reasonably
   without faking variants or breaking a11y/responsive rules? If inventing a
   new recurring look → ask first.
10. If I need to confirm a class exists, grep `appstack.css` / `style.css` — but
    **markup rules still come from this file**, not from CSS alone.

## Anti-patterns

| Instead of… | Use… |
| --- | --- |
| `badge` + `bg-*-subtle` + `text-*` + `border` | `badge badge-subtle-{color}` |
| `btn` + ad-hoc `rounded-pill` / shadow utilities | `btn btn-pill btn-{color}` |
| Bare / utility-restyled alerts | `alert alert-{color}` + `.alert-message` (+ icon/outline as needed) |
| Custom circular icon `div` | `div.stat` / `stat-sm` (optionally inside a metric tile) |
| `data-lucide` in HTMX partials | Font Awesome `fas` / `far` / `fa-fw` |
| One-off CSS for component variants | Classes already provided by `appstack.css` or documented in `style.css` |
| Mixing `nav-underline`, `nav-pills`, and `nav-tabs` on one page | One tab pattern per page |

## Extending the system

New visual variants require updating the shared theme CSS (and/or
`pkg/web/static/css/style.css` for Endeavor-local chrome) **and** this document.
Do not land one-off utility recipes in a single view as a substitute for a
real theme variant.
