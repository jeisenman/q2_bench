# Version the DE plugin as one compatible bundle

The DE plugin is edited locally and distributed to multiple repositories.
Version its configuration definitions, CLI/MCP tools, mocks, and skills as
one release after CLI/MCP builds and mock contract tests pass. Separate
component versions could permit incompatible combinations. Keep each running
factory ticket on its selected bundle version until an explicit upgrade,
so immediate distribution does not change the behavior under active validation.
After an explicit ticket upgrade, rerun all required validation on the new
version. Earlier results remain historical evidence and cannot satisfy the
upgraded ticket's validation requirements.
An upgrade preserves deployment attempts already used; increasing the ticket's
limit requires an explicit user decision.
