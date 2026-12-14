# Running Gluetun on an IPv6-only network

This fork carries a few small patches on top of upstream Gluetun so it works
when the host (or Docker network) has no IPv4 connectivity at all.

## Patches

| Commit | What it does |
| --- | --- |
| `feat(healthcheck): TCP+TLS check dials over IPv4 or IPv6` | The TCP+TLS health check used `tcp4`; it now uses `tcp` (Happy Eyeballs). |
| `feat(healthcheck): DNS small check honors DNS_UPSTREAM_IPV6` | The plain DNS health check uses IPv6 resolvers when `DNS_UPSTREAM_IPV6=on`. |
| `fix(updater): DoH dialer honors DNS_UPSTREAM_IPV6` | The servers data updater resolves over IPv6 DoH when `DNS_UPSTREAM_IPV6=on`. |
| `fix(cli): healthcheck command queries the configured server host` | `HEALTH_SERVER_ADDRESS=[::1]:9999` works with the Docker `HEALTHCHECK`. |
| `feat(docker): optional ALPINE_MIRROR build argument` | Build with an Alpine mirror without editing the Dockerfile. |
| `feat(healthcheck): optional keepalive dials to other addresses` | `HEALTH_KEEPALIVE_ADDRESSES` / `HEALTH_KEEPALIVE_PERIOD`. |

Upstream already selects IPv6 VPN server addresses first when IPv6 is
available, so OpenVPN no longer needs a `tcp6` protocol hack.

## Configuration

```yaml
environment:
  # DNS server upstream, DNS health check and servers updater over IPv6
  - DNS_UPSTREAM_IPV6=on
  # ICMP health check targets reachable over IPv6
  - HEALTH_ICMP_TARGET_IPS=2606:4700:4700::1111,2001:4860:4860::8888
  # Optional: health server on IPv6 loopback
  - HEALTH_SERVER_ADDRESS=[::1]:9999
  # Optional: try the Cloudflare public IP API first
  - PUBLICIP_API=cloudflare,ipinfo,ifconfigco,ip2location
  # Optional: keep connections to neighbor containers alive
  - HEALTH_KEEPALIVE_ADDRESSES=caddy:80,invidious:3000
```

Build with an Alpine mirror:

```sh
docker build --build-arg ALPINE_MIRROR=https://ftp.udx.icscoe.jp/Linux/alpine -t gluetun:ipv6 .
```
