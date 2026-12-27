# 1. Record architecture decisions

Status: accepted

## Context
Decisions of ghfx get lost in chat and heads. Agents and humans need the reasons, not only the code.

## Decision
We record architecture decisions as short files in `docs/decisions/` named `NNNN-title.md` with Context, Decision and Consequences. Superseded decisions stay, with a new status.

## Consequences
Changes that affect structure, dependencies or contracts need a decision record in the same pull request.
