---
description: Semantic HTML, accessibility, responsive layout; AppStack appearance via design.md; Bootstrap before custom CSS
globs: "**/*.html,**/templates/**/*,**/*.css,**/static/css/**/*"
alwaysApply: false
---

# HTML semantics and AppStack styling

**Bootstrap first for layout.** Use Bootstrap grid/flex utilities (`d-flex`, `row`,
`col-*`, `flex-wrap`, `flex-lg-nowrap`, and similar) before adding rules to
`style.css`. One-off or single-view layout CSS is not allowed unless explicitly
requested. `style.css` is for shared Endeavor chrome only; document new shared
variants in `DESIGN.md`.

## 1. HTML tags = intent, not appearance

Use elements for meaning. Use AppStack/Bootstrap classes for how things look.

- **Visual weight only**: use `fw-bold` or `fw-semibold` on a `<span>` or existing element — not `<strong>` / `<b>` just to make text bold.
- **Strong emphasis**: use `<strong>` (optionally with `fw-bold`) when the content is actually emphatic.
- Prefer semantic landmarks and controls (`button`, `label`, `nav`, headings) over generic wrappers when the meaning is clear.
- Keep the correct element, then style it: `<button class="btn btn-link">` for
  link-looking actions; `<a class="btn btn-primary">` for button-looking links.

```html
<!-- ✅ visual weight -->
<span class="fw-semibold">Subheading</span>

<!-- ✅ real emphasis -->
<strong class="fw-bold">Important</strong>

<!-- ❌ bold for looks only -->
<strong>Label</strong>
```

## 2. Accessibility

Prefer correct semantic HTML first. Add ARIA only when the native element does
not already expose the right role or name.

- Use native interactive elements (`button`, `a href`, `label` + control) — not
  clickable `div` / `span`.
- Every control needs an accessible name from a `<label>`, visible text, or
  `aria-label` when the control is icon-only.
- Decorative icons: `aria-hidden="true"`. Do not announce purely visual icons.
- Loading / live status: `role="status"` (or alert) plus `visually-hidden` text
  when there is no visible label.
- Keep Bootstrap/AppStack focus styles; do not remove outlines without an
  equivalent focus indicator.
- For modals, dropdowns, and tabs, keep the `role` / `aria-*` attributes those
  components expect — copy existing patterns rather than inventing new ones.
- **Do not** add redundant ARIA when the element already provides it (for
  example `role="button"` on `<button>`, `aria-label` that duplicates visible
  text, or `role="navigation"` on `<nav>`).

```html
<!-- ✅ native button; visible text is the name — no extra ARIA -->
<button type="button" class="btn btn-primary">Save</button>

<!-- ✅ icon-only needs a name -->
<button type="button" class="btn btn-outline-secondary border-0" aria-label="Copy">
  <i class="fas fa-fw fa-copy" aria-hidden="true"></i>
</button>

<!-- ❌ redundant -->
<button type="button" class="btn btn-primary" role="button">Save</button>
```

## 3. Responsive layout

New UI must work from narrow mobile through desktop. Desktop-only layouts that
merely squeeze on small screens are not acceptable.

- Prefer Bootstrap grid/flex reflow (`col-12 col-sm-*`, `flex-column flex-md-row`,
  `d-flex`, `flex-wrap`, `flex-lg-nowrap`, and similar) over fixed widths or
  custom layout CSS in `style.css`.
- Do not rely on horizontal scroll or truncated critical actions as the mobile
  solution.
- Stack then split: full width on the smallest breakpoint, then multi-column as
  space allows (for example `col-12 col-sm-6 col-xl` for metric tiles).
- Detail layout recipes live in `DESIGN.md`; this rule requires responsive
  behavior to be considered before shipping.

## 4. AppStack appearance comes from the design system

Compose UI with predetermined AppStack patterns from the project design system
document (`DESIGN.md`). That file is the source of truth for badges, buttons,
alerts, cards, tabs, forms, icons, and related markup.

- Prefer listed component variants over inventing looks with utility stacks.
- If nothing close exists, Bootstrap utilities/components may be used for layout
  and reasonable composition — do not break design/a11y/responsive rules just to
  pixel-match a mock. Ask before inventing a new recurring visual variant.
- Use utilities for layout, spacing, and typography (`d-flex`, `mb-*`, `fw-semibold`,
  `text-muted`) — not to fake badge/button/alert variants.
- Confirm a class exists in `pkg/web/static/css/appstack.css` or
  `pkg/web/static/css/style.css` when needed; do not invent class names.
- Shared Endeavor chrome belongs in `style.css` and should be documented in
  `DESIGN.md`. Do not add one-off inline `style` attributes or single-view layout
  CSS tweaks unless explicitly requested. If editing `style.css`, first check
  whether Bootstrap utilities on the HTML can solve the layout.
