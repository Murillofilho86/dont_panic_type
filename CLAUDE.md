# Don't panic type!

A local typing trainer for English on Arch-based Linux, shipped as one Go binary with an embedded web UI.

Read SPEC.md before changing anything.

- Go standard library only; ask before adding a dependency.
- Keep one binary; embed all assets.
- Follow the milestones in order and stop after each one for review.
- Add tests with each feature and run `go test ./...` and `go vet ./...`.
- Never log the résumé or generated answers.
- Display name is "Don't panic type!"; identifiers use `dont-panic-type`.
- Everything is in English: interface text, practice content, code, comments and docs.
- No overengineering: the simplest thing that meets SPEC.md.
- Specialized agents live in `.claude/agents/`: `backend`, `frontend`, `qa`.
