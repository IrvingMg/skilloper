# Generations run as in-process background jobs

A Generation takes 30–120 seconds of LLM time, longer than the server's 30s write timeout and likely longer than hosting proxies allow. `POST /generations` stores a Generation record and returns `202`; a goroutine in the API process calls the LLM and writes the Draft or the failure reason to the record, and the app polls `GET /generations/:id`. We accept that a restart loses running Generations (they are marked failed at startup and the user retries), because Skilloper is a single container with no queue, and adding one for this feature alone is not worth it.

## Considered Options

- **Synchronous request with a longer deadline**: depends on every proxy in front of the app allowing multi-minute requests.
- **Streaming questions as they arrive**: better feedback, but the questions still have to be checked as a whole set and the client gets more complicated.
- **A real job queue (e.g. on Redis)**: survives restarts, but Redis is optional today and only used for rate limiting.
