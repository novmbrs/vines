# Fly.io deployment

This profile runs Vines and Caddy as separate containers in one Fly Machine. Caddy owns public ports 80 and 443 and terminates TLS; Vines remains private on ports 8080 and 8081. Both services use one persistent volume mounted at `/data`.

Fly's multi-container support requires `flyctl` 0.3.152 or newer.

## Configure

`fly.toml` is intentionally ignored so a personal app name, region, image tag, and DNS values do not become project defaults:

```sh
cd deployments/fly
cp fly.example.toml fly.toml
$EDITOR fly.toml
```

Set:

- `app` to a globally unique Fly app name.
- `primary_region` to the region where the volume will live.
- `build.image` to an immutable release or `sha-*` tag when stability matters.
- `VINES_DNS_CNAME` to the canonical hostname other subdomains should target.
- `VINES_DNS_IPV4` and `VINES_DNS_IPV6` after allocating the app addresses.

The environment values are not secrets. Domain mappings are stored in SQLite, not in `fly.toml` or Caddy.

The default image reference is published by this repository's `Container` GitHub workflow. After its first successful run, make the `ghcr.io/novmbrs/vines` package public, or replace the image reference with another registry Fly can access.

## Provision once

Authenticate, create the app, allocate addresses, and create the volume:

```sh
fly auth login
fly apps create YOUR_APP_NAME
fly ips allocate-v4 --app YOUR_APP_NAME
fly ips allocate-v6 --app YOUR_APP_NAME
fly volumes create vines_data --app YOUR_APP_NAME --region YOUR_REGION --size 1
```

A dedicated IPv4 is intentional. Caddy terminates raw TLS itself, and arbitrary managed domains are not registered with Fly's TLS handler. Record the allocated addresses in `fly.toml` before deploying.

Keep this deployment at one Machine: SQLite and Caddy certificate state live on the attached local volume and are not replicated automatically.

## Deploy

From this directory:

```sh
fly deploy
```

The two public service definitions omit Fly connection handlers deliberately. This passes HTTP and TLS through to Caddy instead of terminating TLS at Fly's edge.

## Manage mappings

Run the normal Vines CLI inside its container:

```sh
fly ssh console --container vines --user vines \
  --command "/usr/local/bin/vines --config /etc/vines/config.yaml list"

fly ssh console --container vines --user vines \
  --command "/usr/local/bin/vines --config /etc/vines/config.yaml add example.com https://example.net"
```

The mapping is written to `/data/vines/vines.db` and survives deployments.

## DNS

Point the canonical hostname at the allocated Fly addresses:

```text
A      redirects.example.com  <dedicated Fly IPv4>
AAAA   redirects.example.com  <Fly IPv6>
```

Other subdomains can use a CNAME to that canonical hostname. Apex domains must use the allocated A/AAAA addresses.

## Persistent data

The one-shot `volume-init` container creates `/data/vines` with the stable Vines UID/GID (`10001`). Caddy uses its normal `/data/caddy` storage. Back up the Fly volume; one Machine and one volume imply downtime or data loss if that volume becomes unavailable.
