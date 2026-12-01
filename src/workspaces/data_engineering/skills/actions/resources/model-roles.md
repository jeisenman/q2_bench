# SERR model roles

Use the direction model for interpreting the request, setting scope, selecting
a design, resolving conflicting evidence, and deciding what to do next.
Delegate bounded work by default. Give independent evidence gathering to
couriers and implementation to the workhorse. Accept verified courier results
without rerunning their checks. Intervene when a decision or conflict needs
direction.

For delegated implementation or debugging, select the configured `workhorse`
agent. Give it the accepted behavior, the code it owns, and the checks to run.

For independent fact finding, notebook creation, or execution of a defined
procedure, select the configured `courier` agent. Give each courier a bounded
question or task, the inputs it may use, and the evidence to return. Use
parallel couriers when the tasks are independent and delegation is authorized.
Return ambiguous findings or changes in scope to the direction model.

Read model and reasoning defaults from the project configuration. Follow an
explicit model or effort selection for the requested task. Apply the existing
stage rules for access, communication, and review to every role.
