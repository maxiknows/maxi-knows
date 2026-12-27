# SSH Access

## Overview

SSH is used to administer the Azure VM and deploy Maxi Knows from GitHub Actions. The VM runs AlmaLinux and uses TCP port 22 for SSH. Application authentication is separate from SSH authentication.

## Connecting to the VM

Use an authorized SSH key and the current VM address and account. The following command is an example; replace the placeholders with the actual connection details and the path to your existing private key:

```bash
ssh -i ~/.ssh/<private-key-file> <vm-user>@<vm-host>
```

The VM must be running and SSH access must be allowed by the Azure Network Security Group and the VM firewall. Keep the private key on your own computer, outside the Git repository. The public key must be authorized for the account on the VM.

### Local SSH configuration

An SSH alias can simplify repeated connections. The configuration file is `~/.ssh/config` on Linux and macOS, or `$HOME\.ssh\config` on Windows.

On Windows, the file can be opened or created in PowerShell with:

```powershell
notepad $HOME\.ssh\config
```

Example configuration (replace all angle-bracket placeholders):

```sshconfig
Host maxiknows
    HostName <vm-host>
    User <vm-user>
    IdentityFile ~/.ssh/<private-key-file>
    IdentitiesOnly yes
```

Connect using the alias:

```bash
ssh maxiknows
```

This alias is local to the developer's machine. It is not a Personal Access Token (PAT). GitHub authentication and SSH access to the VM are separate mechanisms.

## SSH security

The documented VM configuration disables SSH password authentication and direct root login. Fail2Ban adds protection against repeated failed SSH authentication attempts. See [Fail2Ban](fail2ban.md) for the configured SSH jail and monitoring commands.

Access is also controlled by the Azure Network Security Group and AlmaLinux firewalld. See [Domain, HTTPS and Nginx](https-and-domain.md#firewall-and-network-access).

When the VM is available, the effective default SSH daemon settings can be inspected with:

```bash
sudo sshd -T | grep -E '^(permitrootlogin|passwordauthentication|pubkeyauthentication) '
```

The documented setup is expected to show disabled root and password login and enabled public-key authentication. This is a read-only check, not a record of a new verification. Account-specific `Match` rules, if present, must also be considered when checking effective settings.

## Automated deployment

The [Go CD workflow](../.github/workflows/deployment.yml) uses SSH and SCP to transfer deployment configuration, run Docker Compose and execute the production smoke test.

The workflow reads connection information from GitHub Actions Secrets:

| Secret name | Purpose |
| --- | --- |
| `SSH_HOST` | VM address |
| `SSH_USER` | SSH account |
| `SSH_PRIVATE_KEY` | Private key used by the deployment workflow |
| `SSH_KNOWN_HOSTS` | Trusted SSH server host key entries |

Only the secret names are documented here. Their values must remain private where sensitive and must not be copied into repository documentation.

The workflow writes the deployment key and known-hosts file into the runner's SSH directory with restricted permissions. It uses `BatchMode=yes` and `StrictHostKeyChecking=yes` when connecting to the VM. Host-key checking verifies the identity of the server; it is separate from authenticating the deployment account with a private key.

If the VM is replaced or its address or host key changes, the deployment connection details and trusted host-key entries must be reviewed. Verify any new host-key fingerprint through a trusted channel before updating the configuration. Do not disable host-key checking to bypass a mismatch.

## Troubleshooting

| Problem | Checks |
| --- | --- |
| `Could not resolve hostname maxiknows` | Check the local SSH alias and configuration filename. |
| `Permission denied (publickey)` | Check the account, selected private key and corresponding authorized public key. |
| Connection timeout or refusal | Check VM power state, current address, network rules and SSH service availability. |
| Host key verification failed | Check the server identity before changing trusted host-key entries. |

On Windows, Notepad may save the configuration as `config.txt` instead of `config`. Inspect the SSH directory with:

```powershell
Get-ChildItem -Force $HOME\.ssh
```

If the alias was saved as `config.txt` and no `config` file already exists, rename it:

```powershell
Rename-Item $HOME\.ssh\config.txt config
```

Inspect whether the alias resolves to the intended hostname without connecting:

```powershell
ssh -G maxiknows | Select-String '^hostname '
```

On Linux or macOS, the equivalent check is:

```bash
ssh -G maxiknows | grep '^hostname '
```

## Verification status

The SSH security settings and local alias are based on the project's setup documentation. The automated deployment settings are based on the repository workflow. The VM's live SSH configuration, firewall rules and current authorized keys have not been independently rechecked since the VM was stopped.

## Related documentation

- [Fail2Ban](fail2ban.md)
- [Domain, HTTPS and Nginx](https-and-domain.md)
- [CI/CD](ci-cd.md)
- [Go CD workflow](../.github/workflows/deployment.yml)
