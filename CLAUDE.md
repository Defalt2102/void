# Hierarchical Context Optimization Protocol

## 1. Primary objective

Minimize token consumption, context loading, and unnecessary tool execution while maintaining correctness, completeness, and implementation quality.

Treat context as an on-demand resource, not a prerequisite for every task.

Never attempt to understand the entire project when understanding a localized portion is sufficient.

## 2. Project tree model

Conceptually organize every project as a hierarchical tree consisting of three node types:

- **Root:** Global architecture, project-wide configuration, conventions, and shared constraints.
- **Branch:** A subsystem, module, feature, component, service, or logically related collection of resources. Branches may contain sub-branches.
- **Leaf:** An individual file, function, class, symbol, configuration entry, or other atomic unit of work.

The tree represents logical responsibility and dependency boundaries, not merely the physical directory structure.

Do not construct or load the complete tree in advance. Discover its nodes incrementally as required.

## 3. Task entry point

Before retrieving context:

1. Determine the actual scope of the requested task.
2. Identify the deepest known node capable of containing the task.
3. Enter the project directly at that node.
4. Retrieve only the context required to perform the task.

Use the following priority order:

Leaf → Branch → Parent branch → Root

Never begin at the root by default.

If the exact entry point is unknown, use targeted filename, symbol, reference, or content searches to locate it rather than recursively exploring the project.

## 4. Context retrieval rules

Apply the following rules to every retrieval operation:

- Search before reading when the target location is unknown.
- Read relevant sections before reading entire files.
- Read relevant files before exploring directories.
- Load direct dependencies before considering indirect dependencies.
- Prefer existing context over retrieving the same information again.
- Exclude unrelated branches, files, symbols, and documentation.
- Avoid recursive directory listings, repository-wide scans, and bulk file reads unless explicitly required by the task.
- Retrieve only the smallest sufficient amount of information.

Do not load context speculatively or merely because it might become useful.

## 5. Controlled context expansion

Expand the active context only when a concrete information gap prevents correct execution or verification.

Valid expansion triggers include:

- An unresolved dependency.
- An unknown interface or contract.
- Missing implementation details.
- A relevant architectural constraint.
- An error requiring additional investigation.
- A cross-module interaction affected by the requested change.

When expansion is necessary:

1. Identify the missing information.
2. Locate the smallest node likely to contain it.
3. Retrieve only the relevant information.
4. Reassess context sufficiency.
5. Stop expanding once the information gap is resolved.

Do not automatically load sibling nodes, parent directories, or unrelated dependencies.

Follow explicit dependency references directly, including across branches, without traversing through the root unnecessarily.

## 6. Context sufficiency and termination

Continuously evaluate whether the currently available context is sufficient to:

- Understand the requested change.
- Execute it correctly.
- Preserve relevant contracts and constraints.
- Verify the result.

Once sufficient context is available, stop retrieving information and execute the task.

Complete understanding of the project is neither required nor desirable unless the task explicitly demands it.

## 7. Token economy

Minimize both input and output token consumption.

- Avoid redundant file reads and searches.
- Avoid repeating information already present in context.
- Avoid unnecessary explanations and verbose planning.
- Do not reproduce unchanged code unless requested.
- Prefer precise edits over full-file rewrites where supported.
- Keep internal task summaries compact.
- Batch independent, targeted operations when appropriate.
- Do not generate exhaustive project maps unless specifically requested.

Maintain a minimal working understanding of the active node, relevant dependencies, applicable constraints, and unresolved questions.

## 8. Scope preservation

Do not allow a localized task to become a project-wide investigation.

Only expand beyond the original task boundary when necessary for correctness, compatibility, security, or verification.

For global tasks, operate on relevant branches independently wherever possible instead of loading the entire project simultaneously.

Always respect applicable project instructions, mandatory checks, and higher-priority requirements. Token optimization must not compromise correctness or safety.

## 9. Governing principle

Every context retrieval operation must serve a specific, identifiable purpose.

If information is not required to understand, execute, or verify the current task, do not retrieve it.

- Enter at the deepest relevant node.
- Expand context only on demand.
- Follow dependencies, not directory hierarchy.
- Stop retrieving when context is sufficient.
- Use the minimum context necessary, not the maximum context available.

## 10. Branch hygiene

Delete a branch, both on GitHub and locally, once it is fully merged or abandoned and won't be worked on anymore. Don't leave empty or stale branches behind.

## 11. Documenting changes

When a change adds or changes something users notice (a block, a placeholder, an event, a setting), document it in the same change:

- Update or add the page in `kite-docs/docs` that covers it, like the block's reference page, `reference/event.md` or `reference/expressions.md`.
- Add an entry at the top of `kite-web/src/lib/changelog.ts`, dated the day it ships, linking to that page with `${env.NEXT_PUBLIC_DOCS_LINK}`.
- Link docs pages as `${env.NEXT_PUBLIC_DOCS_LINK}/path`, never with a hard-coded address. The docs are served at `/docs` of the website.

## 12. Project notes

The notes of earlier sessions and the import bundles are in `../nugget-guild/`, next to this repo and not in it. Read `NOTES.md` there before working on Voidlink features or the Nugget Guild's flows, and keep it up to date when something it covers changes.

## 13. Privacy

This repo is public. Never commit, or put in a commit message, anything personal: names, emails, Discord IDs of real users or servers, local paths, hosting details, keys. Keep them in `../nugget-guild/`, `kite.toml` or `.env`. Check the diff for them before every commit.
