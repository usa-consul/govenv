# govenv

> Environment variable manager with audit logging designed for compliance-heavy deployment pipelines.

---

## Installation

```bash
go install github.com/yourusername/govenv@latest
```

Or download a prebuilt binary from the [Releases](https://github.com/yourusername/govenv/releases) page.

---

## Usage

Set and retrieve environment variables with automatic audit logging:

```bash
# Set a variable (logged with timestamp and caller identity)
govenv set DATABASE_URL "postgres://user:pass@host:5432/db" --env production

# Get a variable
govenv get DATABASE_URL --env production

# List all variables for an environment
govenv list --env production

# View audit log
govenv audit --env production --since 24h
```

Audit logs are written to `~/.govenv/audit.log` by default and include the timestamp, user, action, key name, and environment for every operation.

```
2024-01-15T10:32:01Z  alice  SET  DATABASE_URL  production
2024-01-15T10:35:44Z  bob    GET  DATABASE_URL  production
```

Configuration and secrets are stored in `~/.govenv/` and can be backed by a remote store (e.g., Vault, AWS SSM) via the `--backend` flag.

---

## Configuration

| Flag | Default | Description |
|------|---------|-------------|
| `--env` | `default` | Target environment |
| `--backend` | `local` | Storage backend (`local`, `vault`, `ssm`) |
| `--log` | `~/.govenv/audit.log` | Audit log output path |

---

## Contributing

Pull requests are welcome. Please open an issue first to discuss any significant changes.

---

## License

[MIT](LICENSE)