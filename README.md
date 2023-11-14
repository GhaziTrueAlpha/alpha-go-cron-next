# CronPeek

> Cron expressions are easy to write and miserable to debug once time zones and daylight saving enter the picture. CronPeek expands five-field schedules with names and aliases, then prints the next fire times in any IANA zone, correctly skipping nonexistent spring-forward times and flagging repeated fall-back hours.

**Stack:** Go

**Status:** v0.11.0 development checkpoint (2023-11-14)

## Recent checkpoints
- v0.6.0 (2021-05-02): compute upcoming runs by stepping real minutes in a timezone
- v0.7.0 (2021-05-13): review add CLI flags for timezone, count, UTC output and reference time implementation notes in DEVLOG
- v0.8.0 (2021-09-25): add CLI flags for timezone, count, UTC output and reference time
- v0.9.0 (2021-09-30): prepare annotate repeated local hours across DST fall-back folds implementation notes in DEVLOG
- v0.10.0 (2023-11-05): annotate repeated local hours across DST fall-back folds
- v0.11.0 (2023-11-14): clarify guard impossible schedules and validate CLI input ranges implementation notes in DEVLOG

## Next milestone
- v0.12.0: guard impossible schedules and validate CLI input ranges
