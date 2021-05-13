# CronPeek

> Cron expressions are easy to write and miserable to debug once time zones and daylight saving enter the picture. CronPeek expands five-field schedules with names and aliases, then prints the next fire times in any IANA zone, correctly skipping nonexistent spring-forward times and flagging repeated fall-back hours.

**Stack:** Go

**Status:** v0.7.0 development checkpoint (2021-05-13)

## Recent checkpoints
- v0.2.0 (2020-01-03): tighten add month and weekday names plus @alias shortcuts implementation notes in DEVLOG
- v0.3.0 (2020-04-18): add month and weekday names plus @alias shortcuts
- v0.4.0 (2020-04-26): capture implement vixie day-of-month or day-of-week matching rules implementation notes in DEVLOG
- v0.5.0 (2020-05-09): implement vixie day-of-month or day-of-week matching rules
- v0.6.0 (2021-05-02): compute upcoming runs by stepping real minutes in a timezone
- v0.7.0 (2021-05-13): review add CLI flags for timezone, count, UTC output and reference time implementation notes in DEVLOG

## Next milestone
- v0.8.0: add CLI flags for timezone, count, UTC output and reference time
