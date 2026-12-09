# All quiz creation goes through the Draft wizard

Every way of creating a quiz (building by hand, importing JSON, generating from Study Notes) produces a Draft that the user reviews and edits in the same wizard, and only the wizard's save creates the Quiz. Import therefore no longer saves directly: the client sends the JSON to `POST /quizzes?dry_run=true`, which runs the real converter and validation and returns the would-be quiz without storing it, and LLM output passes through the same converter. We chose this so there is one save path, one review step, and one place (the Go converter) that understands the import format, at the cost of an extra step for imports.

## Considered Options

- **Keep import saving directly**: no preview, so mistakes in imported or LLM-written JSON are only found later, in the edit view.
- **Parse the import format in Dart as well**: two parsers that would drift apart.
- **A separate `POST /quiz-previews` resource**: a "create" that creates nothing; `dry_run` on the real resource is more honest about what it does.
