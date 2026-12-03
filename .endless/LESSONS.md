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

### [2026-10-29] A main-checkout cleanup command that overlaps a land must run before the land, not after
In E-2383 (go-doterr cleanup) main's working tree held uncommitted changes that the task branch reproduced, and I told Mike to run the restore command that clears them after landing. endless worktree land refuses outright while main has uncommitted user changes, so the command had to run first. The plan item (P11) said 'after', and I passed that on without checking how land treats a dirty main. Before telling the user when to run a main-side command, check land's preconditions (endless guide orchestration, Landing the work). I also left .endless/config.json, which was staged on main, out of the command, though land lists it as a blocker too.
- **Project**: go-doterr

### [2026-12-03] Check the lock holder before naming a session as the cause of a declined bind
Planning E-2736 in go-doterr, the SessionStart hook said the bind was declined and that a lock held by another session is the most common cause. I named ES-1517 (the E-2730 session that spawned me) as the likely holder without checking. The lock was actually this session's own, and Mike had to ask E-2730 to investigate. Before blaming a bind failure on a session, run 'endless worktree current' to see who holds the lock. And when the hook says a session is unbound, bind right away ('endless task bind <id>'). Mike relies on session monitor and the tmux status line to orient himself, and neither works for an unbound session, even when only reads are planned.
- **Project**: go-doterr
