# Factory workflow

Factory coordinates independently usable skills in the current harness. It
must not create or rewrite child skills or introduce a separate agent runtime.
Resolve required skill interfaces against the registry; report missing skills.

Inputs are the ticket, owning repository, decision spec, and pinned plugin
version. Grilling establishes measurable criteria, resources, test evidence,
deployment planning, permissions, and limits before implementation begins.

Implementation returns control before deployment and PR filing. Testing uses
only the agreed methods and approved environments. Preserve ticket evidence and
deployment usage across resumption. File a PR only after required criteria pass,
agent review completes, and the user authorizes the push. Never merge the PR.

The canonical definition is SKILL.md in this folder, edited through Harness or
source control. Codex and Claude installation copies remain archived. Changing
this definition does not invoke Factory or grant deployment permissions.

The Communication Agent receives the agreed spec and current workflow state
to explain progress and create learning diagrams, quizzes, and visualizations.
Teaching runs alongside Factory. Quizzes are optional and must not block
implementation. The agent remains a separate dependency; Factory does not
write its definition or replace existing approval and validation gates.
