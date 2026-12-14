# Fail2ban

## Purpose

Fail2ban was installed on the Azure VM to reduce repeated unauthorised SSH authentication attempts. During the project, a review of the SSH logs revealed automated login attempts using invalid usernames.

Fail2ban monitors authentication failures and temporarily bans source IP addresses that exceed the configured threshold. It provides an additional layer of protection alongside SSH key-based authentication, disabled password and root login, firewalld and the Azure Network Security Group (NSG).

Fail2ban runs on the VM host, outside the Docker Compose application stack. It protects SSH access to the VM, not the MaxiKnows web application's login endpoints.

## Installation

The following commands document the installation performed on AlmaLinux 9.8. They are retained for reference and do not need to be run while the VM is shut down.

```bash
sudo dnf config-manager --set-enabled crb
sudo dnf install -y epel-release
sudo dnf install -y fail2ban fail2ban-firewalld fail2ban-systemd
sudo systemctl enable --now firewalld
```

## Configuration

The documented SSH jail configuration was stored in `/etc/fail2ban/jail.local` on the VM:

```ini
[sshd]
enabled = true
backend = systemd
maxretry = 5
findtime = 10m
bantime = 1h
```

| Setting | Purpose |
| --- | --- |
| `enabled = true` | Enables the SSH jail. |
| `backend = systemd` | Reads authentication events from the systemd journal. |
| `maxretry = 5` | Sets the number of matching authentication failures required for a ban. |
| `findtime = 10m` | Counts matching failures from the same IP address within a ten-minute window. |
| `bantime = 1h` | Sets the ban duration to one hour. |

Fail2ban was enabled at boot and started using:

```bash
sudo systemctl enable --now fail2ban
```

## Monitoring and verification

The following commands can be used on the VM if it is brought back online:

| Command | Purpose |
| --- | --- |
| `sudo systemctl status fail2ban` | Check whether the service is running. |
| `sudo fail2ban-client status sshd` | Inspect the SSH jail, detected failures and bans. |
| `sudo journalctl -u sshd -n 30` | Review recent SSH activity. |
| `sudo journalctl -u sshd --since "7 days ago" \| grep -c "Invalid user"` | Count log entries containing invalid usernames. |
| `sudo journalctl -u sshd --since "7 days ago" \| grep "Accepted"` | Review successful SSH authentication events. |

The invalid-username log count is not necessarily the same as the number of failures matched by the Fail2ban filter.

## Status and limitations

- Fail2ban was installed and the SSH jail was reported active during the project.
- The configuration is managed on the VM and is not included in the repository as a deployable configuration file. The exact effective ban action and firewall rules could not be independently verified from the repository.
- No controlled ban test or measured reduction in failed login attempts is documented in the available project records.
- Fail2ban limits repeated attempts from individual IP addresses. It does not replace SSH key authentication or protect against all distributed attacks.
- The Azure VM has been shut down. The configuration describes the final deployed setup, not a currently running service.

## Related documentation

- [SSH access](ssh-access.md)
- [System architecture](system-architecture.md)
