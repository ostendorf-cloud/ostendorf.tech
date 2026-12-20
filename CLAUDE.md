# ostendorf.tech

The site of Simon Ostendorf Veranstaltungstechnik. Three images: a prerendered Nuxt frontend on `static-server` (`web/`, not built yet), a Go API (`cmd/api`, not built yet) and the Go Instagram image service `feed` (`cmd/feed`).

- The conventions are the skills of the plugin `ostendorf-cloud-skills`, enabled in `.claude/settings.json`. They win over habits.
- Every step is a task: `task --list`. `task check` runs every check.
- The old site is `ostendorf-cloud/ostendorf.tech-old`. It is the reference for content, assets and behavior. Its `govue` imports are not used here.
- Nothing is stored on disk. The only secret reader is the feed, which reads the Instagram token from OpenBao.
