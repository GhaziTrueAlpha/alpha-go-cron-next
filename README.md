# CronPeek

> Cron expressions are easy to write and miserable to debug once time zones and daylight saving enter the picture. CronPeek expands five-field schedules with names and aliases, then prints the next fire times in any IANA zone, correctly skipping nonexistent spring-forward times and flagging repeated fall-back hours.

**Stack:** Go

**Status:** v0.19.0 development checkpoint (2026-10-18)

## Recent checkpoints
- v0.14.0 (2026-07-25): add unit tests for parsing, OR day semantics and next runs
- v0.15.0 (2026-08-05): capture add timezone-aware tests for spring-forward gaps and fall-back folds implementation notes in DEVLOG
- v0.16.0 (2026-09-21): add timezone-aware tests for spring-forward gaps and fall-back folds
- v0.17.0 (2026-09-27): prepare fold Sunday seven onto zero and extend single-value step ranges implementation notes in DEVLOG
- v0.18.0 (2026-10-14): fold Sunday seven onto zero and extend single-value step ranges
- v0.19.0 (2026-10-18): review add tests for aliases, invalid expressions and impossible dates implementation notes in DEVLOG

## Next milestone
- v0.20.0: add tests for aliases, invalid expressions and impossible dates
