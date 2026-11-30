# CronPeek

> Cron expressions are easy to write and miserable to debug once time zones and daylight saving enter the picture. CronPeek expands five-field schedules with names and aliases, then prints the next fire times in any IANA zone, correctly skipping nonexistent spring-forward times and flagging repeated fall-back hours.

**Stack:** Go

**Status:** v0.21.0 development checkpoint (2026-11-30)

## Recent checkpoints
- v0.16.0 (2026-09-21): add timezone-aware tests for spring-forward gaps and fall-back folds
- v0.17.0 (2026-09-27): prepare fold Sunday seven onto zero and extend single-value step ranges implementation notes in DEVLOG
- v0.18.0 (2026-10-14): fold Sunday seven onto zero and extend single-value step ranges
- v0.19.0 (2026-10-18): review add tests for aliases, invalid expressions and impossible dates implementation notes in DEVLOG
- v0.20.0 (2026-11-23): add tests for aliases, invalid expressions and impossible dates
- v0.21.0 (2026-11-30): refine finalize CLI usage examples, help exit code and output alignment implementation notes in DEVLOG

## Next milestone
- v1.0.0: finalize CLI usage examples, help exit code and output alignment
