# CronPeek

Cron expressions are easy to write and miserable to debug once time zones and daylight saving enter the picture. CronPeek expands five-field schedules with names and aliases, then prints the next fire times in any IANA zone, correctly skipping nonexistent spring-forward times and flagging repeated fall-back hours.

**Stack:** Go  
**Edition:** Public  
**Maintainer:** Alpha Insiders

## Features
- Five-field cron parser with lists, ranges, steps, month and weekday names and @daily style aliases
- Vixie-style day-of-month OR day-of-week semantics with Sunday accepted as both 0 and 7
- Timezone-aware next-run search that steps real minutes, so DST gaps never produce phantom runs
- DST fold annotations plus --from, --count and --utc flags for reproducible schedule checks

## Quick start
```bash
Run go run . --tz Europe/Berlin --count 3 "*/15 9-17 * * MON-FRI". Reproduce DST behavior with go run . --from 2026-03-07T12:00:00Z --tz America/New_York "30 2 * * *". Execute go test ./... for parser, timezone and fold assertions.
```

## Project layout
- `CHANGELOG.md`
- `LICENSE`
- `README.md`
- `VERSION`
- `cron.go`
- `cron_test.go`
- `docs/DEVLOG.md`
- `go.mod`
- `main.go`

## Versioning
This repository follows a versioned commit timeline: each commit in the history records a concrete milestone, starting from 0.1.0 up to v1.0.0. See `CHANGELOG.md` for the full release timeline.

## License
MIT © 2026 Alpha Insiders
