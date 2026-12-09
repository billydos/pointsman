---
name: changelog
description: Writing CHANGELOG version entries in three languages at once — CHANGELOG.md in English is canonical, CHANGELOG.ru.md and CHANGELOG.de.md are its translation twins. Pins the change range between two explicit commits (never HEAD), maps Conventional Commit types to sections and aggregates commits into user-visible changes. The entry format is pinned by TEMPLATE.md, TEMPLATE.ru.md and TEMPLATE.de.md in this skill's directory.
---

# Changelog (changelog)

A version entry describes changes between **two explicit commits**. The range is never «commit → HEAD»: HEAD is a moving pointer — tomorrow it includes the changelog commit itself, then the next version's work, and the entry and its analysis stop matching. Both bounds are written down as hashes and stay verifiable at any later moment.

Every entry is written three times in one run: in `CHANGELOG.md` (English, canonical), in `CHANGELOG.ru.md` and in `CHANGELOG.de.md`. The three files are translation twins by STYLEGUIDE-PROSE §6: one structure, the same facts and identifiers, each text in its own language. An entry that exists in one file only is not allowed. The entry format is pinned by `TEMPLATE.md`, `TEMPLATE.ru.md` and `TEMPLATE.de.md` in this directory, one template per changelog file; commit headers stay Russian.

## Text of an entry

- The prose follows STYLEGUIDE-PROSE.md (§8 for English, §9 for Russian, §4 for German quotation marks). Telegraphic style is forbidden: a bullet consists of full sentences with one thought each, up to 25 words, without chains of «;» and «—» and without «X — Y» constructions that lack a verb.
- Parentheses are at most one pair per sentence and without nesting. Longer content becomes a separate sentence.
- An entry of the first release describes the state the project has (`includes`, «включает», „umfasst“). Entries of later releases describe the change (`now supports`, «теперь поддерживает», „unterstützt jetzt“).
- Identifiers, hashes, dates and verbatim strings are identical in the three files. Terms come from the project's own texts: `docs/en`, `docs/ru`, `docs/de` and the bundles `internal/i18n/bundle_{en,ru,de}.go`.
- The range line is the single exception to the parenthesis rule: its format is fixed by the template files, and this skill parses it.

## Range: two explicit commits

- **End** — the last content commit of the release, an explicit hash:
  - the user named a commit — use it;
  - not named — resolve the current tip once (`git rev-parse HEAD`), write the resulting hash down, and from then on use only the hash: in `git log` commands and in the range line. The literal `HEAD` does not appear anywhere.
  - the entry being written (its own `docs: add changelog …` commit) is created on top of the end commit and never gets inside any range.
- **Start** — the previous release boundary:
  - the latest entry of `CHANGELOG.md` gives it: the hash after «to commit» («по коммит» in `CHANGELOG.ru.md`, „bis Commit“ in `CHANGELOG.de.md`); the three files must name the same hash;
  - no entries yet — the previous version tag's commit (`git rev-parse <tag>^{commit}`) or the root commit;
  - the first entry has no range start, so its range line names only the end: "Changes up to commit `<hash>` (YYYY-MM-DD)." in `CHANGELOG.md`, «Изменения по коммит `<hash>` (YYYY-MM-DD).» in `CHANGELOG.ru.md`, „Änderungen bis Commit `<hash>` (YYYY-MM-DD).“ in `CHANGELOG.de.md`;
  - the previous release's `docs: add changelog …` commit may fall inside the range this way — it is a service commit and is not listed.
- Range: `git log <start-hash>..<end-hash>`. Tag and branch names are not bounds: they drift; a hash does not.

If content commits landed after the entry was written but before tagging — extend the end to the new last content commit and update the range line in all three files.

## Section mapping

| Commits in range | `CHANGELOG.md` (en) | `CHANGELOG.ru.md` | `CHANGELOG.de.md` |
|---|---|---|---|
| `feat!`/`fix!` or `BREAKING CHANGE` footer | **Breaking changes** (first; mandatory when present in range) | **Несовместимые изменения** | **Inkompatible Änderungen** |
| `feat` | **Added** | **Добавлено** | **Hinzugefügt** |
| `refactor`, `perf` and behavior-affecting changes | **Changed** | **Изменено** | **Geändert** |
| `fix` | **Fixed** | **Исправлено** | **Behoben** |
| `docs`, `chore`, `ci`, `build`, `test`, `style`, `revert` | **Documentation and misc** | **Документация и прочее** | **Dokumentation und Sonstiges** |

- Empty sections are removed; section order follows the template, and the section names are taken from this table verbatim.
- `refactor` goes to **Changed** / **Изменено** / **Geändert** only when behavior at the boundaries changed (CLI argument handling, REST contract, error texts); purely internal restructuring gets one compact bullet there or goes to **Documentation and misc** / **Документация и прочее** / **Dokumentation und Sonstiges**.
- Service commits about the changelog itself (`docs: add changelog …`) are never listed.
- Consumers are CLI users, REST clients, embedders of the library, `data/` importers, CI and docs readers — a change visible to any of them is listed.

## Aggregation

- A bullet is a user-visible change, not a commit: several atomic commits implementing one change merge into one bullet.
- A campaign (audit findings, one refactor split into commits) gets a lead-in line with sub-bullets, one per fix; the lead-in form for each language is in the template files.
- Bullets of the breaking section spell out the migration: affected contracts, what was, what became, required steps.
- Identifiers — commands, flags, codes, tables, files — in backticks; wrap long bullets; details go to sub-bullets.

## Workflow

1. Read `CHANGELOG.md`; take the start hash from the latest entry (or the previous tag/root commit). Check that `CHANGELOG.ru.md` and `CHANGELOG.de.md` carry the same latest entry; a lagging file is brought level first.
2. Fix the end hash (rules above); verify both: `git show -s --format='%h %cs %s' <hash>`.
3. Collect commits: `git log --no-merges --format='%h %s' <start>..<end>`; full bodies when the `BREAKING CHANGE` footer or details matter.
4. Map to sections and aggregate. Write the English entry from `TEMPLATE.md`, the Russian one from `TEMPLATE.ru.md` and the German one from `TEMPLATE.de.md`, as symmetric twins: the same sentences, bullets and identifiers in the same order.
5. Insert the new section right after `# Changelog` in each of the three files. The language navigation block at the top of a file and the previous entries stay untouched.
6. Check the equivalence of the three sections against the checklist.

## Checklist before finishing

- [ ] Range is `<hash>..<hash>`: two explicit commits; no `HEAD` and no branch/tag names as bounds — neither in commands nor in the range line.
- [ ] End = last content commit; this entry's own docs commit is outside the range; the previous release's changelog commit is not listed.
- [ ] Every bullet traces to a commit inside the range; hashes and dates are real (`git show -s`).
- [ ] The breaking section is present iff the range has `!` or a `BREAKING CHANGE` footer.
- [ ] Empty sections removed; previous entries untouched.
- [ ] The new entry is present in all three files, right after `# Changelog` in each.
- [ ] The three sections are equivalent: the same headings, bullets and sentences per bullet; the same identifiers in backticks, hashes, dates and verbatim strings. `.github/workflows/release.yml` takes the release notes from the section `## <tag>` of `CHANGELOG.md`, so the English section must be complete on its own.
- [ ] The text follows STYLEGUIDE-PROSE in each language: full sentences, no telegraphic chains, identifiers in backticks.
- [ ] Each text follows its template file: `TEMPLATE.md`, `TEMPLATE.ru.md`, `TEMPLATE.de.md`; section order and the range line are as in the template.

## Examples

Good range lines (the existing v0.3.0 entry):

```
Changes from v0.2.0 (commit `7636443`, 2026-11-30) to commit `277ab62` (2026-12-04).
Изменения с v0.2.0 (коммит `7636443`, 2026-11-30) по коммит `277ab62` (2026-12-04).
Änderungen von v0.2.0 (Commit `7636443`, 2026-11-30) bis Commit `277ab62` (2026-12-04).
```

Bad:

```
Изменения с v0.3.0 по HEAD.   — HEAD moves: the entry lies starting tomorrow
git log v0.3.0..HEAD          — same mistake in analysis
git log 277ab62..HEAD         — pulls in the docs commit and next-version work
entry in CHANGELOG.md only    — the Russian and German files lag behind
```
