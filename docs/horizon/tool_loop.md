# Horizon Tool-Calling Loop

This document describes `inferenceWithTools`, the function that coordinates model inference and tool execution. Its implementation is in [`pkg/horizon/tools.go`](../../pkg/horizon/tools.go).

## Short version

0. (before `inferenceWithTools`) Prepare the capability provider.
1. Get the configured tool-turn limit and the optional capability provider.
2. If tool calling is unavailable, make one ordinary model request.
3. Otherwise, list and advertise the available tools.
4. Ask the model for a response.
5. If it requests tools, validate and execute them, add their results to the conversation, and ask the model again.
6. Stop at a final response, cancellation, validation failure, provider failure, or the configured turn limit.

## Step-by-step

### 0. Prepare the capability provider

Before `inferenceWithTools` starts, the runner prepares the capability provider for the current execution. Gyro's preparation code is in [`pkg/gyro/capabilities.go`](../../pkg/gyro/capabilities.go).

Gyro resolves exactly one capability scope when one is available:

- the experiment ID, when the generation belongs to an experiment;
- otherwise the release ID, when the generation belongs to a release.
- otherwise the task's explicit capability selection from [`horizon.Task.Capabilities`](../../pkg/horizon/task.go).

The scope is passed to the MCP [`ProviderFactory`](../../pkg/mcp/contracts.go), which loads the selected capabilities and creates a request-local provider. That provider contains the active tools and knows how to route calls to their integrations.

The provider is stored on the current runner and exposed through `CapabilityRunner` in [`pkg/horizon/capability.go`](../../pkg/horizon/capability.go). Horizon receives it from the runner; it does not resolve experiment, release, or MCP data itself.

If no experiment, release, or task-level capability scope exists, the execution can remain an ordinary single-pass inference. The provider is not stored on the cached model provider or in the Horizon task snapshot.

### 1. Determine whether the tool loop is active

`inferenceWithTools` reads `MaxToolTurns` from [`pkg/horizon/config.go`](../../pkg/horizon/config.go).

- A positive value enables the bounded tool loop.
- `0` disables tool calling.
- An omitted configuration value defaults to `8`.

It then checks whether the runner implements [`CapabilityRunner`](../../pkg/horizon/capability.go) and obtains its capability provider.

If the limit is zero or there is no provider, Horizon calls [`Generate`](../../pkg/horizon/horizon.go) once and returns that response, ignoring any tool call requests.

### 2. List the tools

When the loop is active, Horizon calls `ListTools` from the provider contract in [`pkg/horizon/capabilities/tools.go`](../../pkg/horizon/capabilities/tools.go).

This happens once, before the first model request. The returned definitions are copied into [`Request.Tools`](../../pkg/horizon/request.go).

Only these definitions are advertised to the model. Horizon does not expose tools that the provider did not return.

### 3. Send a model request

Horizon calls the guarded `Generate` helper for each turn. The helper calls the runner's model implementation and returns a neutral [`Response`](../../pkg/horizon/response.go).

The OpenAI adapters are:

- [`pkg/horizon/openai/chat.go`](../../pkg/horizon/openai/chat.go)
- [`pkg/horizon/openai/responses.go`](../../pkg/horizon/openai/responses.go)

When tools are advertised, they send:

- `tool_choice: "auto"` — the model may answer directly or call tools;
- `parallel_tool_calls: true` — the model may return multiple calls in one response.

`parallel_tool_calls` does not make execution concurrent. Horizon executes returned calls sequentially, in the order received.

Each attempted model request increments the inference invocation count. Model and tool usage is accumulated across turns.

### 4. Decide whether the response is final

If the response has no tool calls, it is final and the loop returns it.

If the response contains one or more tool calls, it is intermediate, even if it also contains text. That text is preserved as conversation history but is not selected as the final output.

### 5. Preserve the assistant tool-call message

Horizon converts the response into an assistant transcript message using `assistantTranscript` in [`pkg/horizon/tools.go`](../../pkg/horizon/tools.go).

The message preserves:

- assistant text, if any;
- every requested tool call;
- every model-generated call ID.

This history is needed so the next model request can understand what it requested.

### 6. Validate every tool call

Horizon matches each model call against the definitions returned by `ListTools`.

The call is rejected before remote execution when:

- its call ID is missing;
- its tool name was not advertised;
- its arguments are not valid JSON.

The relevant typed errors are defined in [`pkg/horizon/errors/errors.go`](../../pkg/horizon/errors/errors.go).

After matching a call, Horizon copies the trusted `ToolID` and `IntegrationID` from the advertised definition onto the call. These identities come from the selected tool definition, not from the model.

Invalid calls do not invoke a provider and do not create tool-usage records.

### 7. Invoke the tools

Each valid call increments the generation's tool-call count and is passed to `Provider.InvokeTool`.

The MCP implementation is in [`pkg/mcp/tools.go`](../../pkg/mcp/tools.go). It:

1. Resolves the model-facing name to a selected tool.
2. Checks the integration and tool identity.
3. Routes the call to the original MCP tool name.
4. Sends it to the remote MCP server.
5. Converts the result into a neutral `ToolResult`.

Calls in one model response are executed sequentially.

### 8. Handle tool results

Every result retains the original call ID so the model can match the result to the call that produced it.

If a tool returns `IsError=true`, Horizon preserves that error result and returns it to the model as tool output. The model can then recover, try another tool, or answer directly.

If the provider returns a Go error, Horizon creates an error result containing the error text and the original call ID. That result is also returned to the model when execution can continue.

A tool error is recoverable by default. It does not automatically become the generation's terminal error.

### 9. Record tool usage

For each actual provider invocation, Horizon records tool usage by integration, persisting it once at the end of the full loop:

- invocation count;
- error count;
- latency.

The tool usage contract is defined in [`pkg/horizon/capability.go`](../../pkg/horizon/capability.go). Prompt and resource actions are not recorded by this loop.

If the runner implements `ToolUsageRecorder`, Horizon sends it the accumulated usage for each integration. Gyro persists it through [`pkg/gyro/capabilities.go`](../../pkg/gyro/capabilities.go).

A usage-recorder failure is logged and does not fail an otherwise successful model/tool exchange.

### 10. Add results to the next request

Horizon converts each result into a tool transcript message using `toolTranscript` in [`pkg/horizon/tools.go`](../../pkg/horizon/tools.go).

The next request includes:

1. the assistant's tool-call message;
2. the corresponding tool result;
3. the call ID that links them.

The provider adapters reconstruct the native history:

- Chat Completions uses an assistant tool-call message followed by tool messages.
- Responses uses function-call items followed by function-call-output items.

### 11. Repeat until completion

Horizon sends the updated request to the model again. The same process repeats:

```text
model response
  → tool calls?
      no  → return final response
      yes → validate
             → invoke sequentially
             → append results
             → ask model again
```

The loop checks the context timeout before each model turn and before each tool invocation. Cancellation stops execution and returns the context error.

### 12. Enforce the maximum tool-turn limit

`MaxToolTurns` limits model/tool turns, not individual calls.

For example, with a limit of `2`, the model may return multiple calls in each of two tool turns. Horizon executes all calls in an allowed turn. If the model continues returning calls after the limit, Horizon returns `ErrMaxToolTurns`.

Tool usage already accumulated before the terminal failure is still flushed.

## Failure modes

| Situation                                   | Behavior                                                             |
| ------------------------------------------- | -------------------------------------------------------------------- |
| Tool calling disabled with `MaxToolTurns=0` | One model request; tool metadata is ignored.                         |
| No capability provider                      | One model request; tool metadata is ignored.                         |
| `ListTools` fails                           | The loop stops before model inference.                               |
| Model inference fails                       | The loop stops and returns the model error.                          |
| Model returns no usable output              | `ErrNoModelOutput` is returned by the surrounding Horizon execution. |
| Tool name is not advertised                 | The call is rejected before provider invocation.                     |
| Tool call ID is missing                     | The call is rejected before provider invocation.                     |
| Tool arguments are invalid JSON             | The call is rejected before provider invocation.                     |
| Tool returns `IsError`                      | The error result is returned to the model for recovery.              |
| Tool provider returns an error              | An error result is returned to the model when possible.              |
| Context is canceled                         | Execution stops and the context error is returned.                   |
| Model keeps returning calls                 | `ErrMaxToolTurns` is returned.                                       |
| Tool usage recording fails                  | The failure is logged; the exchange continues.                       |
