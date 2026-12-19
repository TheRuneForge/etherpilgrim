# etherpilgrim

A small Docker L2TP client, written in Go and packaged on Alpine Linux.

## Status

Early implementation. The container starts an L2TP client using `xl2tpd` and PPP.
The initial implementation targets **plain L2TP with PPP credentials**. L2TP/IPsec
is not enabled yet; confirm the router's VPN security mode before using this against
a real endpoint.

## Requirements

- Docker Engine or a Docker-compatible Podman setup
- Linux host with PPP and PPP-over-L2TP kernel support
- `/dev/ppp` available on the host
- Container permissions: `NET_ADMIN` and access to `/dev/ppp`
- A container runtime/network setup that permits PPP interfaces and route changes; rootless Podman support must be verified on the target host

## Configuration

Create a `.env` file next to `compose.yaml`:

```dotenv
L2TP_SERVER=router.example.net
L2TP_USERNAME=vpn-user
L2TP_PASSWORD=change-me
```

Keep `.env` private; it is excluded from Git.

Start the client:

```sh
docker compose up --build -d
docker compose logs -f etherpilgrim
```

The health check reports healthy only while the configured PPP interface (default
`ppp0`) exists and is up. The HTTP health endpoint listens on port 8080 inside
the container and is not published to the host by the example Compose file.

A workload that should use the VPN can share the client's network namespace by
setting `network_mode: "service:etherpilgrim"`. The client pins a host route to
the L2TP server through the original underlay gateway before PPP installs its
default route, preventing the outer L2TP packets from being routed back into the
tunnel.

## Environment variables

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `L2TP_SERVER` | yes | — | Router's reachable IP address or hostname |
| `L2TP_USERNAME` | yes | — | PPP username |
| `L2TP_PASSWORD` | yes | — | PPP password |
| `L2TP_NAME` | no | `etherpilgrim` | Local xl2tpd connection name |
| `PPP_INTERFACE` | no | `ppp0` | Interface used by the health check |
| `PPP_MTU` | no | `1410` | PPP MTU/MRU (576–1500) |
| `HEALTH_ADDR` | no | `:8080` | Health HTTP listen address |

## Security notes

- The container needs network administration capability to configure its PPP link.
- Credentials are written only inside the container with mode `0600`.
- Do not publish port 8080 outside a trusted network; it is intended for local health checks.
- No Docker socket is mounted into the container.
- This project does not modify host routes or firewall rules automatically.

## Development

```sh
go test ./...
go vet ./...
go build ./cmd/etherpilgrim
```

## Workflow dependency policy

GitHub's Actions policy requires `.github/workflows/actions.lock`, which records immutable
commit resolutions for workflow action references. Keep the file updated with
`gh actions-lock` whenever an action reference changes.
