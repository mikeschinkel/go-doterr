# Lessons Learned

A capture log of corrections, newest last. Entries are appended by
`endless lesson write`, which commits this file on the main checkout as it
writes — so recording a lesson never waits on a task landing, and never
dirties a worktree.

## Format

```
### [YYYY-MM-DD] One-line summary
<the lesson — what went wrong, why, and the rule that replaces it>
- **Project**: <project>
```

---

## Entries

### [2026-10-29] Verify suites outside the endless repo are verify.toml, not verify.sh (ED-1640)
In E-2383 (go-doterr cleanup) the spawn prompt asked for a verify.sh sourcing .endless/tasks/_harness.sh. The repo had no harness, so I copied _harness.sh, _guard.sh and tasks/CLAUDE.md from the endless checkout and wrote a verify.sh. Mike pointed to ED-1640: every new suite, in every project, is a verify.toml manifest; verify.sh is the endless repo's legacy form and _harness.sh/_guard.sh exist only there. Before writing a suite, check the current guide and decisions rather than a prompt's wording; when a prompt names a missing harness, write verify.toml instead of importing the harness. He cited ED-1550 (filing is the exception) alongside it.
- **Project**: go-doterr
