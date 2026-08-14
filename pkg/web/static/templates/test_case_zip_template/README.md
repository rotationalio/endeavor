# Test Case Upload Instructions

> **Important:** This README is for your reference only. Endeavor ignores this file during upload, but **do not rely on that**—create your upload ZIP from test-case folders only.

This example archive shows how to add test cases in bulk using three supported input types:

- `application/json` — structured JSON objects
- `text/plain` — plain text input
- `text/markdown` — Markdown-formatted text input

Use the folders in this archive as a starting point, edit them for your own test cases, then create a new ZIP containing your test-case folders before uploading.

## How to upload test cases

1. Click the **Add Test Case** button in Endeavor.
2. Select the **Upload** tab.
3. Click **Choose File** and select your ZIP archive.
4. Click **Upload Test Cases**.
5. If the upload succeeds, the new test cases appear in the Test Cases table and a success message is shown.

Only one ZIP file may be uploaded at a time. Each file may contain one or more test cases.

## ZIP archive layout

Each test case lives in its own folder. The folder name becomes the test case slug when imported.

```
your-test-cases.zip
├── bug-report-json/
│   └── testcase.yaml
├── billing-text/
│   └── testcase.yaml
└── how-to-markdown/
    └── testcase.yaml
```

Include one folder per test case. Each folder must contain a `testcase.yaml` file.

## Known issues

### macOS Finder metadata

On macOS, compressing folders with Finder (**Compress** or **Archive Utility**) can add hidden `__MACOSX` and `._*` files to the ZIP. Endeavor ignores these during upload.

If upload still fails after using Finder:

1. Confirm each test-case folder contains a `testcase.yaml` file.
2. Confirm the ZIP contains the test-case folders directly—not a single wrapper folder around them.
3. Create the archive from Terminal instead:

```bash
zip -r my-test-cases.zip bug-report-json billing-text how-to-markdown
```

## Fields in testcase.yaml

| Field | Required | Description |
| --- | --- | --- |
| `title` | Yes | The test case name shown in Endeavor. |
| `description` | No | Optional short description for the test case. |
| `context` | Yes | The test case input. Format depends on `context_type` (see below). |
| `context_type` | No | MIME type for the input, such as `application/json`, `text/plain`, or `text/markdown`. Defaults to `application/json` when omitted. |

## Context types and examples

The three example folders in this archive demonstrate each supported context type.

### application/json

Use structured YAML (or JSON) for nested objects and arrays. See `bug-report-json/testcase.yaml`:

```yaml
title: Bug Report
description: Example test case with structured JSON input (application/json).
context:
  customer:
    name: Marcus Webb
    tier: pro
  ticket:
    body: After adding JSON test cases to Classify Support Tickets, the prompt preview dropdown remains disabled even though cases appear in the Test Cases tab.
    channel: in-app
    product: Endeavor Studio
    subject: Experiment preview select stays disabled
context_type: application/json
```

### text/plain

Use a JSON-encoded string for plain text input. See `billing-text/testcase.yaml`:

```yaml
title: Billing Text
description: Example test case with plain text input (text/plain).
context: '{"context": "Customer: Ava Chen (enterprise)\nSubject: Invoice charged twice for March\n..."}'
context_type: text/plain
```

The `context` value is a single-quoted YAML string containing JSON. Use `\n` for line breaks inside the text.

### text/markdown

Use the same JSON-encoded string format as `text/plain`, but set `context_type` to `text/markdown`. See `how-to-markdown/testcase.yaml`:

```yaml
title: How To - Markdown
description: Example test case with Markdown-formatted text input (text/markdown).
context: '{"context": "Customer: Priya Nair (starter)\nSubject: How do I export test cases?\n..."}'
context_type: text/markdown
```

You may include Markdown syntax (headings, lists, emphasis, and so on) inside the `context` string.

## Creating your own test cases

1. Extract this example ZIP if you have not already done so.
2. Read these instructions.
3. Copy one of the example folders and rename it. The folder name becomes the imported slug (for example, `refund-request/`).
4. Edit `testcase.yaml` with your title, description, context, and `context_type`.
5. Select your test-case folders and create a new `.zip` archive. On macOS, see **Known issues** if you use Finder to compress folders.
6. Upload the archive from the **Upload** tab.

## Tips

- Match the `context_type` to the input type your task expects.
- Keep folder names short and descriptive. They are used as slugs and must be unique within the upload.
- Every folder in the ZIP must contain its own `testcase.yaml`. Do not add empty folders or unrelated files to the archive.
