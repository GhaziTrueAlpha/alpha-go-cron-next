# CronPeek

> Cron expressions are easy to write and miserable to debug once time zones and daylight saving enter the picture. CronPeek expands five-field schedules with names and aliases, then prints the next fire times in any IANA zone, correctly skipping nonexistent spring-forward times and flagging repeated fall-back hours.

**Stack:** Go

**Status:** v0.4.0 development checkpoint (2020-04-26)

## Recent checkpoints
- v0.1.0 (2019-12-28): initialize cronpeek module and five-field bitmask parser
- v0.2.0 (2020-01-03): tighten add month and weekday names plus @alias shortcuts implementation notes in DEVLOG
- v0.3.0 (2020-04-18): add month and weekday names plus @alias shortcuts
- v0.4.0 (2020-04-26): capture implement vixie day-of-month or day-of-week matching rules implementation notes in DEVLOG

## Next milestone
- v0.5.0: implement vixie day-of-month or day-of-week matching rules
