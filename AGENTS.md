# Agent instructions

## README standard

- Keep the README aligned with the commands, configuration, integrations, and workflows that exist in this repository.
- Start with the Bedatty Engineering logo, project name, and a short description of what the tool does. Use badges only for facts that can be verified from the repository or its published releases.
- Explain the main use case near the top and include a copyable quick-start example.
- Use a GitHub-compatible Mermaid diagram when it clarifies real data or control flow. Keep it specific to the current implementation and update it when that flow changes.
- Use a small number of meaningful emojis in README section headings and Mermaid node labels. Update contents links to GitHub's generated anchors for emoji-prefixed headings (for example, `#-features`).
- Keep a contents list for long READMEs. Verify section anchors, repository links, and local file links when editing it.
- Preserve the installation, shell integration, AWS profile and SSO, changelog, and maintainer automation guidance while those features exist.
- Keep examples runnable and never include account IDs, credentials, or machine-specific paths.

For `awsp`, diagrams should show how profiles from AWS CLI configuration are selected, checked with AWS STS, and applied to the current shell. Show SSO login only for profiles whose SSO session needs it.

## README footer

- End the repository README with the shared Bedatty Engineering footer from [the organization README](https://github.com/Bedatty-Engineering/.github/blob/main/README.md). Keep it identical across repositories.
- Do not add a separate `Credits` section just to repeat Bedatty Engineering ownership or maintainer attribution. Keep license and copyright notices in their own section.
