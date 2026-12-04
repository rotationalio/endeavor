---
name: htmx-documentation
description: >-
  Directs agents to the official HTMX reference when implementing or debugging
  partial updates, swaps, triggers, extensions, headers, or out-of-band content,
  while respecting this repo's global request config and forked form-json extension.
  Use when editing HTML templates under pkg/web/templates that use hx-* attributes,
  when changing pkg/web/htmx response helpers, pkg/web/static/js/main.js HTMX
  listeners, pkg/web/static/js/htmx/form-json.js, or when the user mentions HTMX,
  hx-boost, hyperscript, or server-driven HTML updates.
---

# HTMX in this codebase

## When to open the docs

Do **not** rely only on memory for HTMX core behavior. Fetch or read official documentation when any of the following apply:

- Choosing or combining `hx-swap`, `hx-target`, `hx-select`, `hx-swap-oob`, or `hx-boost`
- Custom `hx-trigger` syntax (delays, throttling, filters, `from:`, `once`, `revealed`, etc.)
- Request/response details: `HX-Request` headers, `HX-Trigger` response headers, redirects, status codes, or error swapping
- Core extension wiring or lifecycle events (`htmx:*`, `hx-on`, `htmx.trigger`) unrelated to JSON body encoding
- Anything edge-case or version-specific (attribute precedence, `hx-vals`, `hx-include`, `hx-params`)

## Canonical sources

Prefer **current** official material:

- Reference / concepts: https://htmx.org/docs/
- Attribute index: https://htmx.org/reference/
- Extensions (upstream reference only): https://htmx.org/extensions/

Use **WebFetch** (or a browser) on those URLs when you need exact attribute names, swap strategies, or trigger grammar. Prefer the reference page for a single attribute over guessing from similar frameworks.

## Project HTMX conventions

### Global `Accept` header

All HTMX requests get `Accept: text/html` from a `htmx:configRequest` listener on `document.body` in `pkg/web/static/js/main.js` (along with CSRF when present). The default expectation is HTML partial responses for swaps. Individual elements may still set `hx-headers` for exceptions.

### `form-json` extension

Forms using `hx-ext="form-json"` are **not** governed by the vanilla upstream `form-json` extension alone. The authoritative behavior is `pkg/web/static/js/htmx/form-json.js`: JSON body encoding, nested keys, `data-omit-empty`, `data-json-type`, `data-no-newlines`, the `ignore-deep-key` attribute, `Content-Type: application/json` on `htmx:configRequest`, etc.

When debugging or changing JSON request shape for those forms: **read `form-json.js`**. Use htmx.org for generic `hx-*` semantics; use **this file** for how fields become JSON.

## Project orientation (non-authoritative)

Templates under `pkg/web/templates/` commonly use `hx-post` / `hx-get`, `hx-ext="form-json"`, `hx-swap` / `hx-target`, `hx-trigger` with custom events (often `from:body`), `hx-include`, `hx-swap-oob`, and `hx-on::…`. Go helpers for response headers live in `pkg/web/htmx/htmx.go`. Match existing patterns; verify non-obvious HTMX behavior in the official docs and non-obvious JSON encoding in `form-json.js`.

## After reading docs and code

- Implement to match documented HTMX behavior, this repo's HTML/Go/JS patterns, and `form-json.js` where applicable.
- If upstream HTMX docs and this repo's extension or listeners disagree, follow **this repo's code** for request shape and global headers, and official docs for core attribute semantics unless you confirm a deliberate override.