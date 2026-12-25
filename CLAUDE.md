# ostendorf.tech

The site of Simon Ostendorf Veranstaltungstechnik. Three images: a prerendered Nuxt frontend on `static-server` (`web/`), a Go API (`cmd/api`, `api/openapi.yaml`) and the Go Instagram image service `feed` (`cmd/feed`).

- The conventions are the skills of the plugin `ostendorf-cloud-skills`, enabled in `.claude/settings.json`. They win over habits.
- Every step is a task: `task --list`. `task check` runs every check.
- The old site is `ostendorf-cloud/ostendorf.tech-old`. It is the reference for content, assets and behavior. Its `govue` imports are not used here.
- The German site addresses visitors with "Sie", by decision of the owner. This wins over the "du" of the skill `writing`. `task check:wording` does not read the locale files, so read a changed German text against `references/german.md` of that skill by hand.
- Nothing is stored on disk. The only secret reader is the feed, which reads the Instagram token from OpenBao.
- The API starts from `api/openapi.yaml`. `task generate` writes `internal/apigen`, which is committed and never edited. `internal/api` implements its strict server interface.
- The API runs as one replica with the deployment strategy Recreate. Its rate limits, the ceiling of 50 mails per hour and the record of used proofs of work live in memory, and the key of the proofs is drawn at start. A second replica doubles every limit.
- The SMTP password is the only secret of the API. It is read from `SMTP_PASSWORD` or `SMTP_PASSWORD_FILE` and never printed. `SMTP_PLAIN=true` allows mail without TLS for the local mail catcher and is refused together with credentials.
- Code is Apache-2.0, content is all rights reserved: a new content file goes into `NOTICE`, and into `EXEMPT_PATHS` of `scripts/license_files.py` instead of getting an SPDX line when the check covers its type.
