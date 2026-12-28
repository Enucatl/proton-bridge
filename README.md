# QuarkBridge - the minimalistic container ProtonBridge

[![image](https://img.shields.io/badge/image-ghcr.io%2Fenucatl%2Fproton--bridge-2496ED?logo=docker&logoColor=white)](https://github.com/Enucatl/proton-bridge/pkgs/container/proton-bridge)
[![latest tag](https://ghcr-badge.egpl.dev/enucatl/proton-bridge/latest_tag?label=latest&ignore=latest,sha256*)](https://github.com/Enucatl/proton-bridge/pkgs/container/proton-bridge)
[![image size](https://ghcr-badge.egpl.dev/enucatl/proton-bridge/size?tag=latest&label=image%20size)](https://github.com/Enucatl/proton-bridge/pkgs/container/proton-bridge)
[![downloads](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fghcr-badge.elias.eu.org%2Fapi%2FEnucatl%2Fproton-bridge%2Fproton-bridge&query=downloadCount&label=docker%20pulls&color=2496ED&logo=docker&logoColor=white)](https://github.com/Enucatl/proton-bridge/pkgs/container/proton-bridge)
[![build](https://img.shields.io/github/actions/workflow/status/Enucatl/proton-bridge/headless.yml?branch=main&label=build)](https://github.com/Enucatl/proton-bridge/actions/workflows/headless.yml)
[![latest dependencies](https://img.shields.io/github/actions/workflow/status/Enucatl/proton-bridge/latest-deps.yml?branch=main&label=latest%20dependencies)](https://github.com/Enucatl/proton-bridge/actions/workflows/latest-deps.yml)
[![scan](https://img.shields.io/badge/scan-Trivy-1904DA?logo=trivy&logoColor=white)](https://github.com/Enucatl/proton-bridge/actions/workflows/headless.yml)
[![security](https://img.shields.io/badge/vulnerabilities-GitHub%20Security-2EA44F?logo=github&logoColor=white)](https://github.com/Enucatl/proton-bridge/security/code-scanning)

## What is this fork about?

Run Proton Mail Bridge as a minimal headless containerized service,
while retaining upstream mail synchronization, IMAP/SMTP, SQLite storage, and
Proton API security checks.

## Principles

This fork supports one deployment model, a headless containerized service.
We preserve upstream Proton Bridge implementations where possible, reuse
existing interfaces and configuration, and keep fork-specific code small.
Our compatibility target is the headless container.

### Simplifications

- One process runs as PID 1, with native listeners, healthchecks, and graceful shutdown.
- Distroless runtime with no shell, supervisor, or `socat` forwarding.
- No GUI, desktop IPC, desktop integrations, OS keychain, or FIDO2 dependencies.
- A vault key file replaces the `pass`/GPG/keychain stack.
- Operators deploy updates; Bridge does not update itself.

### Improvements

- Allow post-quantum TLS certificates (ML-DSA).
- Require implicit TLS for every IMAP and SMTP connection.
- Reject invalid keys, damaged vaults, and invalid configured certificates without resetting state.
- Prevent concurrent processes from accessing the same state.
- Deploy as nonroot with a read-only root filesystem, drop all capabilities
- Disable telemetry, crash reports, and TLS diagnostic uploads.
- Remove the "funny" `crash@bandicoot` login that lets anyone crash your Bridge over the network without authenticating.
- Pin build dependencies and runtime base images for reproducible builds.
- Test compatibility with the latest dependencies in a separate workflow.
- Run integration tests, race detection, vulnerability and secret scans, and
  container smoke tests before promoting release tags.
- Sync faster with improved concurrency.

## Usage

### 1. Generate the secret key

For a fresh installation, generate a 32-byte key and grant the container's
mapped host UID read access. This example uses `101000` for container UID `1000`
with a remap base of `100000`; use your mapped UID (`1000` without remapping):

```sh
mkdir -p -m 0700 secrets
(umask 077; set -C; openssl rand 32 > secrets/vault_key)
sudo setfacl -m u:101000:--x secrets
sudo setfacl -m u:101000:r-- secrets/vault_key
```

Keep this key when reusing existing data; a new key cannot decrypt it.

### 2. Run and log in

Save the Compose example below as `compose.yaml`, then open the interactive CLI:

```sh
docker compose stop bridge
docker compose run --rm bridge --cli --vault-key-file /run/secrets/bridge_vault_key
```

At the Bridge prompt, run `login` and follow the password prompts. For two-factor
authentication, only TOTP is supported. Then run `info 0` to get your mail client
credentials and `exit` to close the CLI.

### 3. Run noninteractive with Docker Compose

```yaml
services:
  bridge:
    image: ghcr.io/enucatl/proton-bridge:latest
    platform: linux/amd64
    user: "1000:1000"
    command: ["--noninteractive", "--vault-key-file", "/run/secrets/bridge_vault_key"]
    restart: unless-stopped
    stop_grace_period: 20s
    logging:
      driver: local
      options:
        max-size: "10m"
        max-file: "3"
    read_only: true
    cap_drop:
      - ALL
    security_opt:
      - no-new-privileges:true
    ports:
      - "127.0.0.1:10243:1143"
      - "127.0.0.1:10125:1025"
    volumes:
      - bridge_data:/data
      # Optional: mount existing certificates, readable by the mapped container UID.
      # If omitted, Bridge creates and persists a self-signed certificate.
      # - ./certs/cert.pem:/protonmail/certs/cert.pem:ro
      # - ./certs/key.pem:/protonmail/certs/key.pem:ro
    tmpfs:
      - /tmp:rw,noexec,nosuid,uid=1000,gid=1000,mode=700
    secrets:
      - bridge_vault_key

volumes:
  bridge_data:

secrets:
  bridge_vault_key:
    file: ./secrets/vault_key
```

```sh
docker compose up -d
docker compose logs bridge
```

On the Bridge host, connect your mail client to `127.0.0.1`, with IMAP on
`10243` and SMTP on `10125`, using **SSL/TLS** and the credentials from
`info 0`. Trust the default self-signed certificate in your mail client.

At startup, Bridge exports the public TLS certificate chain served by IMAP and
SMTP to `/data/tls-cert.pem`. Use this file to establish trust in your mail client.
The export contains only public certificates. With a custom data directory,
Bridge writes `tls-cert.pem` there.

To allow LAN access, replace `127.0.0.1` in both port mappings with the
Bridge host's LAN IP address. Mount a certificate that your mail clients
trust and that covers the hostname they use to connect.

### Use a custom data directory

For a new installation under `/data/bridge`, set these fields under
`services.bridge`. The existing volume keeps the directory writable, and
the healthcheck reads the public certificate Bridge exports there.

```yaml
command: ["--noninteractive", "--vault-key-file", "/run/secrets/bridge_vault_key", "--data-dir", "/data/bridge"]
healthcheck:
  test: ["CMD", "/proton-bridge-headless", "--healthcheck", "--data-dir", "/data/bridge"]
```

Use the same directory when opening the provisioning CLI.

```sh
docker compose stop bridge
docker compose run --rm bridge --cli --vault-key-file /run/secrets/bridge_vault_key --data-dir /data/bridge
```

Wait for Docker to verify both TLS listener greetings with the configured probe.

```sh
docker compose up -d --wait bridge
```

Copyright (c) 2026 Proton AG
