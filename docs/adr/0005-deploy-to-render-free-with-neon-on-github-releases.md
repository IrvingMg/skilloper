# Deploy to Render Free with Neon, on GitHub Releases

The first version runs on Render's free web service with a Neon free Postgres database, both in Frankfurt, at $0 a month and with no card. Leapcell, the previous plan, no longer offers a free always-running server. Publishing a GitHub Release (`vX.Y.Z`, SemVer) runs CI, builds the Docker image in GitHub Actions, pushes it to `ghcr.io/irvingmg/skilloper` as `vX.Y.Z` and `latest`, and calls Render's deploy hook with that tag. Pushes to `main` only run CI. Running the Release workflow by hand with an earlier version redeploys that image, which is the rollback. The public image is also what anyone self-hosting would run.

We accept Render Free's limits for a personal first version:
- The app sleeps after 15 minutes without requests and takes about a minute to wake.
- Render may restart it at any time, which loses running Generations (they are marked failed, see ADR 0002) and resets the in-memory rate limits and failed-login counts.
- Outbound bandwidth is 5 GB a month, and going over suspends the service until the next month.

The app polls a Generation while it runs, so sleeping doesn't cut one short. The next step up is Render Starter ($7 a month), which doesn't sleep. The filesystem is wiped on every restart, so SQLite is not an option there: the app uses Postgres. Neon doesn't delete idle databases and offers a 6-hour restore window; real backups are `make backup-db`, run by hand.

## Considered Options

- **Leapcell Hobby**: serverless only; a running server needs a paid plan.
- **Koyeb**: no free tier for new accounts since February 2026.
- **Fly.io**: always on with a volume for SQLite, but needs a card, bills past the $5 monthly credit, and has a weaker reliability record.
- **Oracle Cloud Always Free VM**: the most resources, but we'd run the server ourselves, idle VMs can be reclaimed, sign-up often fails for lack of capacity, and it needs an arm64 image.
- **Railway, Google Cloud Run, Azure Container Apps**: they scale to zero or sleep in ways that cut background Generations short, and Railway's free plan has no custom domains.
- **Render's own free Postgres**: deleted 30 days after creation.
- **Render building from the Dockerfile**: the Flutter build would use up the 500 free build minutes; building in Actions also gives every release its own image to roll back to or self-host.
- **A separate `main` branch for production next to `develop`**: one more merge per release for a single developer; a Release already marks what is deployed.
