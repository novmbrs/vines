# Vines

Vines is a small, self-hosted redirect service written in Go. Point many domains at one server, map each hostname to an exact destination URL, and let Caddy manage HTTPS certificates on demand.

```text
DNS -> Caddy :80/:443 -> Vines :8080 -> exact 301/302 destination
                |
                +---- private certificate check -> Vines :8081
```

Vines is infrastructure-agnostic. The included container and Compose setup can run anywhere with persistent storage and public ports 80 and 443.

## Features

- Exact hostname-to-URL redirects; incoming paths and queries are discarded
- `301` or `302` status codes, defaulting to the safer `302`
- Cobra CLI for complete mapping CRUD
- Human-editable YAML configuration with `config init`, `show`, and `edit`
- Embedded SQLite database
- Caddy on-demand TLS authorization for enabled domains only
- Conservative IPv4/IPv6 discovery and printable DNS instructions
- Structured JSON logging through Go's `slog`

## Install from source

Required Go 1.26, older versions probably also work fine.

```sh
go install github.com/novmbrs/vines/cmd/vines@latest
vines config init
vines config edit
```

`config edit` uses `$VISUAL`, then `$EDITOR`. The default configuration path is the operating system's user config directory, usually `~/.config/vines/config.yaml`. Override it with `--config` or `VINES_CONFIG`.

## Manage redirects

```sh
vines add example.com 'https://youtube.com/watch?v=123'
vines get example.com
vines list

vines update example.com --destination https://example.com/new
vines update example.com --status 301
vines update example.com --disable
vines update example.com --enable

vines remove example.com
```

`add` prints the DNS records the domain needs. Vines treats `example.com` and `www.example.com` as separate mappings.

## DNS behavior

For an apex domain, Vines prints configured or detected address records:

```text
A      @  203.0.113.10
AAAA   @  2001:db8::10
```

For a subdomain, it prefers the canonical hostname configured by `dns.cname`:

```text
CNAME  go.example.com  redirects.example.net.
```

Point that canonical hostname to the server with `A`/`AAAA` records first. Only publish an `AAAA` record when IPv6 reaches the server correctly.

Explicit `dns.ipv4` and `dns.ipv6` values take precedence. With `dns.auto_detect` enabled, Vines fills missing values from globally routable addresses assigned to local network interfaces. It deliberately ignores loopback, link-local, and private addresses. A process cannot reliably discover an external address supplied through NAT, so configure that address explicitly or through the environment.

## Run with Caddy and Docker Compose

Copy and edit the configuration:

```sh
cp configs/vines.example.yaml configs/vines.yaml
$EDITOR configs/vines.yaml
```

Start the stack:

```sh
docker compose -f deployments/compose.yaml up -d --build
```

Manage mappings with one-off containers:

```sh
docker compose -f deployments/compose.yaml run --rm vines add example.com https://example.net
docker compose -f deployments/compose.yaml run --rm vines list
```

The Compose deployment exposes only Caddy. Vines' redirect and certificate-authorization listeners remain on the private container network. The SQLite database and Caddy certificate data use separate persistent volumes.

To build only the portable Vines image:

```sh
docker build -f build/package/Dockerfile -t vines .
```

### Fly.io

A single-Machine, multi-container Fly profile is available under [`deployments/fly`](deployments/fly). It runs the published Vines image beside Caddy with raw HTTP/TLS passthrough and persistent SQLite/certificate storage. The personal `fly.toml` is ignored; copy and edit the tracked example before provisioning the app.

## Configuration

```yaml
server:
    listen: :8080
    caddy_listen: 127.0.0.1:8081

database:
    path: data/vines.db

dns:
    cname: redirects.example.net
    ipv4: 203.0.113.10
    ipv6: ""
    auto_detect: true

logging:
    level: info
```

Relative database paths are resolved relative to the configuration file. Supported log levels are `debug`, `info`, `warn`, and `error`. Unknown YAML fields are rejected to catch mistakes.

Environment overrides are useful in containers:

| Variable                | Configuration field     |
| ----------------------- | ----------------------- |
| `VINES_CONFIG`          | configuration file path |
| `VINES_LISTEN`          | `server.listen`         |
| `VINES_CADDY_LISTEN`    | `server.caddy_listen`   |
| `VINES_DATABASE_PATH`   | `database.path`         |
| `VINES_DNS_CNAME`       | `dns.cname`             |
| `VINES_DNS_IPV4`        | `dns.ipv4`              |
| `VINES_DNS_IPV6`        | `dns.ipv6`              |
| `VINES_DNS_AUTO_DETECT` | `dns.auto_detect`       |
| `VINES_LOG_LEVEL`       | `logging.level`         |

## Caddy integration

Caddy's on-demand TLS must be restricted. The included Caddyfile asks Vines whether a hostname is an enabled mapping before Caddy obtains or loads its certificate:

```caddy
{
	on_demand_tls {
		ask http://vines:8081/allow
	}
}

https:// {
	tls {
		on_demand
	}
	reverse_proxy vines:8080
}
```

For a same-host installation outside Compose, keep `server.caddy_listen` on its default loopback address and use `http://127.0.0.1:8081/allow` in Caddy. Never expose the Caddy authorization listener publicly.

## Project layout

```text
cmd/vines/           executable entrypoint
internal/cli/        Cobra commands
internal/config/     YAML configuration
internal/dns/        DNS instruction generation
internal/domain/     mapping validation and model
internal/httpserver/ redirect and Caddy HTTP handlers
internal/logging/    slog construction
internal/store/      SQLite persistence
build/package/       container packaging
configs/             configuration templates
deployments/         portable Compose deployment
```

Only application-private code lives under `internal`; there is no public `pkg` API yet.
