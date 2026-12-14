# Domain, HTTPS and Nginx

## Overview

Maxi Knows uses the domain `maxi-knows.dk` and Nginx as a reverse proxy in front of the Go application. This document describes the final production configuration after the PostgreSQL migration and records the original domain and HTTPS setup.

The Azure VM has been shut down. The configuration remains documented, but the service is no longer running on that VM. The current external DNS and certificate status have not been verified.

HTTPS encrypts traffic between the browser and Nginx. It is also needed for two features in the application:

- The weather widget uses the browser's Geolocation API, which requires a secure context.
- Authentication uses session cookies with the `Secure` attribute.

## Domain and DNS

The domain was registered through one.com and activated through Punktum.dk. Two DNS A records were configured to point to the public IP address of the Azure VM:

| Domain | Record type | Destination |
|---|---|---|
| `maxi-knows.dk` | A | Azure VM public IPv4 address |
| `www.maxi-knows.dk` | A | Azure VM public IPv4 address |

DNS resolution can be checked with:

```bash
nslookup maxi-knows.dk
nslookup www.maxi-knows.dk
```

During the original setup, different DNS resolvers returned different results, including `NXDOMAIN` and `SERVFAIL`. The A records, nameservers and domain activation were checked before continuing.

## Firewall and network access

TCP ports 80 and 443 were opened in both the Azure Network Security Group and AlmaLinux firewalld. Port 22 was retained for SSH access.

| Port | Purpose |
|---|---|
| 22 | SSH administration and deployment |
| 80 | HTTP redirect and certificate validation during initial setup |
| 443 | HTTPS |

The production [Docker Compose configuration](../compose.yaml) publishes only Nginx's ports 80 and 443. The application, PostgreSQL, Prometheus and Grafana do not publish their own ports to the host. They communicate through the Compose network.

To inspect firewalld on the VM:

```bash
sudo firewall-cmd --list-services
sudo firewall-cmd --list-ports
```

The active Azure inbound rules should be checked separately. In particular, removal of the earlier inbound rule for port 8080 was not confirmed in the setup logs. The Compose configuration no longer publishes that port regardless of the old rule.

See [Fail2Ban](fail2ban.md) for SSH protection.

## Let's Encrypt certificate

Certbot was run in a temporary Docker container using standalone mode to obtain a certificate for both domain names. The original command was:

```bash
sudo docker run --rm -it \
  -p 80:80 \
  -v /etc/letsencrypt:/etc/letsencrypt \
  certbot/certbot certonly --standalone \
  -d maxi-knows.dk \
  -d www.maxi-knows.dk
```

This command documents the initial issuance. It requires the domain names to resolve to the VM, inbound HTTP access and port 80 to be free. Do not run it unchanged while Nginx is already using port 80.

The certificates and private keys are stored on the VM under `/etc/letsencrypt`, outside the Git repository. Nginx reads them through a read-only mount:

```yaml
- /etc/letsencrypt:/etc/letsencrypt:ro
```

The Nginx configuration uses `fullchain.pem` and `privkey.pem` under `/etc/letsencrypt/live/maxi-knows.dk/`.

Automatic certificate renewal was not configured. At issuance, the recorded certificate expiry was after the planned project shutdown. If the system is brought back online, verify that the certificate is still valid and arrange renewal if necessary. Standalone renewal requires freeing port 80 or using another validation method.

## Nginx reverse proxy

The configuration is stored in [nginx/nginx.conf](../nginx/nginx.conf). Nginx runs as a separate Docker Compose service and handles TLS rather than requiring the Go application to manage certificates itself.

| Incoming request | Destination or response |
|---|---|
| HTTP on port 80 | HTTP 301 redirect to HTTPS |
| HTTPS on port 443, `/` and other application paths | `http://maxi-knows:8080` |
| HTTPS, `/grafana/` | `http://grafana:3000` |
| HTTPS, exact path `/metrics` | HTTP 403 Forbidden |

Prometheus scrapes application metrics directly through the Compose network, so it does not need public access to `/metrics`.

Nginx forwards the `Host`, `X-Real-IP`, `X-Forwarded-For` and `X-Forwarded-Proto` headers to the application and Grafana. Grafana is configured to run under the `/grafana/` subpath.

The connections from Nginx to its upstream services use HTTP within the Compose network. HTTPS terminates at Nginx.

## Deployment

The [Go CD workflow](../.github/workflows/deployment.yml) copies the Compose configuration, Nginx configuration, Prometheus configuration and Grafana dashboard JSON to the VM over SSH/SCP. It then validates the Compose configuration, pulls the images and starts the services. The workflow loads `.env.production` and `.env.grafana` on the VM.

The production smoke test uses `https://maxi-knows.dk`. CI tests use a separate environment and access the Go application directly on port 8080.

The certificate files remain on the VM and are not transferred by the deployment workflow.

## Verification and troubleshooting

During the original HTTPS setup, an Nginx configuration test failed because a standalone test container was not connected to the Compose network and could not resolve the `maxi-knows` service name. The test passed when run on the VM using the Compose network. The certificate mount was also verified on AlmaLinux with SELinux enabled, without requiring SELinux policy changes.

The original HTTPS setup was verified by loading the website over HTTPS, using the weather widget and testing login and logout. The PostgreSQL migration log records a successful deployment with all five production containers running. The migration did not replace the HTTPS configuration with a different architecture.

When the VM and services are running, the following read-only checks can be used to inspect the configuration and HTTP responses from the deployed site. Run the Compose command from the deployment directory on the VM:

```bash
sudo docker compose --env-file .env.grafana --env-file .env.production exec nginx nginx -t
curl -I http://maxi-knows.dk/
curl -I https://maxi-knows.dk/
curl -I https://maxi-knows.dk/metrics
```

The first HTTP request should return a 301 redirect, and the HTTPS request to `/metrics` should return 403. These commands are verification instructions, not a record of checks performed after the VM was stopped.

## Related documentation

- [Authentication and session management](authentication.md)
- [Fail2Ban](fail2ban.md)
- [PostgreSQL migration](postgresql-migration.md)
- [CI/CD and deployment status](ci-cd.md)
- [SSH access](ssh-access.md)
