# SERR workflow architecture

Spec, Execute, Review, and Reflect are the lifecycle entry points. Stage
folders contain the skill manifests. Supporting folders contain the reusable
procedures. Shared references live under `references/`. Service skills live
under `../resources/actions/`.
Enforce service access at the MCP boundary. The harness invokes stages and
runs approved iteration.

Follow the [task record](references/task-record.md) and
[stage communication procedure](../resources/actions/communications/SKILL.md)
after each stage. Keep local task records out of Git. Check all skill links and both
harness entry paths when lifecycle content moves. Run the repository quality
checks.
