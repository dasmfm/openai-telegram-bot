# Model migration audit: GPT-5.2 → GPT-6.1 Sol → GPT-6.2 Sol

Reviewed on December 2, 2026. Version 0.3.0 changes only the main model
default to `gpt-6.2-sol`; the router, image and transcription models are unchanged.
Existing `OPENAI_MODEL` environment overrides still take precedence.

## Compatibility and behavior

| Area | Difference | Bot assessment |
|---|---|---|
| Reasoning | GPT-5.2 defaults to `none`; Sol 6.1/6.2 default to `medium` and do not support `none`. | We omit reasoning settings, so requests remain valid, but latency and billed reasoning tokens can change. No automatic switch to `low` without measuring quality. |
| Sampling | Sol reasoning requests do not support custom `temperature`, `top_p` or log probabilities. | None are sent. |
| API and tools | Sol tool calling requires Responses. | Already using Responses. No model-executed tools are enabled; image routing is application code. |
| Conversation state | Newer models can reuse reasoning if prior response items are available. | We replay visible messages, not response IDs or reasoning items. This remains supported but does not preserve reasoning across turns. |
| GPT-6.2 prefix edits | Editing the history before a reasoning item can remove that reasoning. | No reasoning items are replayed, so this does not change our current history handling. |
| GPT-6.2 instructions | Top-level `instructions` follow `input`; stable instructions should be in the input prefix for caching. | We do not set top-level `instructions`. The system prompt is already the first input message. |
| Prompt caching | GPT-5.6+ introduces cache-write billing and new cache options. | We use implicit caching and send no legacy `prompt_cache_retention`. No compatibility fix needed; cache savings are not guaranteed. |
| Images | GPT-5.6+ `auto` detail preserves original dimensions; large images can cost more or exceed patch limits. | We currently use `auto`. Kept unchanged to avoid reducing visual quality; a photo size/cost policy needs representative image measurements. |
| Response output | Responses can contain reasoning, intermediate commentary and multiple text parts. | Fixed first-fragment-only extraction: skip commentary and reasoning, concatenate answer text without changing its whitespace or HTML. |
| Unfinished output | An HTTP-successful response can still be `incomplete` or `failed`. | Reject unfinished responses rather than send/store truncated output as a successful answer. Do not retry a successful HTTP response automatically. |
| Formatting | New model behavior can change verbosity and instruction following. | Existing Telegram HTML prompt and splitting remain. Mock tests cannot prove actual model compliance. |

These output-handling defects also existed before GPT-6.1; the audit does not
establish that a particular production failure was caused by the model change.

## Automated coverage

- Request-contract tests for GPT-5.2, GPT-6.1 Sol and GPT-6.2 Sol: Responses
  endpoint, model, ordered history, system prompt prefix, image/file input and
  absence of incompatible parameters.
- Response tests: reasoning before text, multiple text parts/messages, commentary
  followed by a final answer, phase-less legacy messages and commentary-only output.
- HTTP tests reject incomplete/failed responses, including partial HTML, without
  application-level retries.
- Configuration tests cover new defaults and explicit model overrides.

## Remaining live validation

No paid model requests are made by these tests. Before judging model quality,
compare representative Russian conversations, follow-up questions, photo/file
inputs, refusals and Telegram HTML output. Measure latency against the configured
120-second timeout and total cost including reasoning and cache writes. Also test
short and long answers; mock tests check integration, not model quality.

## Sources

- [GPT-5.2](https://developers.openai.com/api/docs/models/gpt-5.2)
- [GPT-6.1 Sol](https://developers.openai.com/api/docs/models/gpt-6.1-sol)
- [GPT-5.6 migration](https://developers.openai.com/api/docs/guides/latest-model/gpt-5.6)
- [GPT-6 migration](https://developers.openai.com/api/docs/guides/latest-model/gpt-6-astra)
- [GPT-6.2 migration](https://developers.openai.com/api/docs/guides/latest-model)
- [Reasoning and conversation state](https://developers.openai.com/api/docs/guides/reasoning)
