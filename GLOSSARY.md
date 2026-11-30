# Harness platform

Shared glossary for specs maintained in qtwo_bench, including specs that span
multiple repositories. Record agreed domain terms here; implementation choices
belong in the relevant decision spec and ADRs.

## Plugins

**DE plugin**:
The installable Data Engineering bundle of configuration definitions, tools,
real and mock behavior, and skills.

**Plugin release**:
One compatible version of the entire plugin bundle that has passed its
required release checks.

**Installed copy**:
A repository's local copy of a plugin release. Local edits can make it differ
from that release until the edits are resolved.

**Distribution conflict**:
A local edit that an incoming plugin release would overwrite. The affected
repository waits for a decision while distribution to other repositories continues.

**Pinned plugin version**:
The plugin version selected for a running factory ticket. A newer distributed
release does not change that selection without an explicit upgrade.

**Ticket plugin upgrade**:
An explicit change to a running ticket's selected plugin version. It requires
all ticket validation to pass again on the new version and preserves the
ticket's deployment cycle count.

## Factory

**Factory**:
An optional orchestrator that combines individually usable skills to specify
and complete a development ticket under its agreed execution rules.

**Factory ticket**:
A unit of development work with an agreed scope, success criteria, dependencies,
resource requirements, and execution limits.

**Ticket worktree**:
An isolated repository checkout assigned to one factory ticket, separate from
other tickets and the primary checkout.

**Decision spec**:
The repository document that records accepted design decisions, supporting
evidence, success criteria, and unresolved questions as grilling proceeds.

**Grilling with docs**:
A design interview grounded in repository and supporting evidence, with
decisions and agreed terms recorded as they become clear.

**Success criterion**:
A specific, verifiable outcome agreed for the ticket. Every required criterion
must pass before filing a PR.

**Connection preflight**:
The required real connection checks for all resources needed to make and test
the change, performed at the end of grilling before coding begins.

**Deployment cycle**:
One Alpha deployment attempt, followed by validation and review when possible.
Failed deployment attempts count; coding and local tests do not.

**Sandbox**:
An execution mode in which every tool uses its mock behavior and no tool
reaches a real endpoint.

**Alpha availability**:
Whether the shared Alpha environment is available for the proposed work,
based on current coordination evidence rather than deployment approval alone.
