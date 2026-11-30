---
name: sdlc-communication
type: workflow
description: Explain progress, result, and decision rationale.
when_to_invoke: When an SDLC workflow step finishes or the user requests an explanation.
---

# Communication

At the end of each completed SDLC step, create a bare-bones, standalone HTML
file that explains the result. Also give the user a short chat update with the
file link. During implementation, offer brief architecture learning without
blocking work.

## HTML content

Keep the page short and readable. Explain:

- What happened or changed.
- Why the step was needed and the decision rationale, based on recorded
  evidence. Give concise rationale; do not expose private chain-of-thought.
- The relevant architecture or key implementation features.
- The outcome, evidence, and any open issue or next step.

Use links that let the reader verify the claims. Link repository-specific
claims to the relevant source, spec, test, or review. Add direct links to
authoritative public documentation for relevant standards, APIs, or system
behavior. Check that each external link is relevant and resolves. Do not use an
external reference as evidence for a local implementation detail. Label source
and external reference links clearly.

## HTML format

Create one self-contained `.html` file for each completed step at
`outputs/sdlc/<ticket-or-session>/<step>.html`; use a short descriptive session
name when there is no ticket. Do not put internal run IDs, trace IDs, agent
digests, or retained metric names or values in the filename or page.

Use the HTML Living Standard: `<!doctype html>`, `<html lang="en">`, UTF-8
charset, viewport metadata, a useful `<title>`, and semantic `<header>`,
`<main>`, section headings, and `<footer>` where useful. Use plain text and
descriptive hyperlinks. Inline a small amount of CSS only when it improves
readability. Do not require JavaScript, a build step, external assets, or a
network connection to read the file. Keep headings in a clear hierarchy and
link text meaningful out of context.

Reference standards: [WHATWG HTML Living Standard](https://html.spec.whatwg.org/multipage/)
and [W3C WAI page-structure guidance](https://www.w3.org/WAI/tutorials/page-structure/).

## External communication

For a Slack completion notice, prepare the message and destination first; send
only when the user has explicitly authorized sending. Never expose internal
run, trace, agent, or metric metadata in human-facing output.
