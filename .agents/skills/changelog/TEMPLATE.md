<!-- Template of a version section for CHANGELOG.md (English, canonical).
     The rules are in SKILL.md; the translation twins of this template are
     TEMPLATE.ru.md and TEMPLATE.de.md. -->

# Changelog

## vX.Y.Z

Changes from vX.Y.W (commit `<start-hash>`, YYYY-MM-DD) to commit `<end-hash>` (YYYY-MM-DD).

### Breaking changes

- <Broken behavior and the migration path: affected contracts (REST, data format, error codes, locales, DB schema), what was and what became.>
  - <Consequences: schema version change, re-creation of databases, new mandatory steps.>

### Added

- <Area>: <the new capability and where it shows — CLI / REST / format / library.>

### Changed

- <Area>: <the behavior change; the differences at the boundaries: was → became.>

### Fixed

- <Area>: <what was broken and how it is fixed.>
- <For a series of fixes — a lead-in line with the occasion (audit, regression) and sub-bullets:>
  After <occasion>:
  - <Fix 1.>
  - <Fix 2.>

### Documentation and misc

- <docs / chore / ci / build / style / test changes, merged into compact bullets.>
