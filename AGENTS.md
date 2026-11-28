# Repository language

Use English for all repository content, including source code, identifiers, comments, documentation, examples, configuration, and commit messages, regardless of the language used in conversation.

# Commit conventions

Write all commit messages in English and follow this format:

```text
type(scope): message
```

- Use a lowercase type and scope. Keep the scope short and relevant to the changed area.
- Write the message in the imperative mood, starting with a lowercase verb. Keep it concise and omit the trailing period.
- Choose a semantic type that describes the change, such as `feat`, `fix`, `docs`, `refactor`, `test`, `build`, `ci`, or `chore`.
- Make each commit atomic: include one coherent change that can be understood, reviewed, and reverted independently. Split unrelated changes into separate commits.
- Keep each commit focused on one purpose; do not combine unrelated features, fixes, or cleanup.
- For breaking changes, add a `BREAKING CHANGE:` footer explaining the impact and migration path.

Example:

```text
feat(billing): add cost summary endpoint
```
