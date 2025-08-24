# CronPeek

> Cron expressions are easy to write and miserable to debug once time zones and daylight saving enter the picture. CronPeek expands five-field schedules with names and aliases, then prints the next fire times in any IANA zone, correctly skipping nonexistent spring-forward times and flagging repeated fall-back hours.

**Stack:** Go

**Status:** v0.13.0 development checkpoint (2025-08-24)

## Recent checkpoints
- v0.8.0 (2021-09-25): add CLI flags for timezone, count, UTC output and reference time
- v0.9.0 (2021-09-30): prepare annotate repeated local hours across DST fall-back folds implementation notes in DEVLOG
- v0.10.0 (2023-11-05): annotate repeated local hours across DST fall-back folds
- v0.11.0 (2023-11-14): clarify guard impossible schedules and validate CLI input ranges implementation notes in DEVLOG
- v0.12.0 (2025-08-16): guard impossible schedules and validate CLI input ranges
- v0.13.0 (2025-08-24): clarify add unit tests for parsing, OR day semantics and next runs implementation notes in DEVLOG

## Next milestone
- v0.14.0: add unit tests for parsing, OR day semantics and next runs
