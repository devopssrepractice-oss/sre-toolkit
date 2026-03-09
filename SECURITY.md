# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

## Reporting a Vulnerability

The SRE Toolkit team takes security seriously. If you discover a security vulnerability, please report it responsibly.

### How to Report

**DO NOT** open a public issue for security vulnerabilities.

1. **Email:** Send a detailed report to **security@devopssrepractice.dev**
2. **Subject:** `[SECURITY] SRE Toolkit — Brief description`
3. **Include:**
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

### Response Timeline

| Action | Timeline |
|--------|----------|
| Acknowledgment | Within 48 hours |
| Initial assessment | Within 5 business days |
| Fix development | Within 30 days for critical issues |
| Public disclosure | After fix is released |

### What to Expect

- We will acknowledge your report promptly
- We will work with you to understand and validate the issue
- We will develop and test a fix
- We will credit you in the release notes (unless you prefer anonymity)

### Scope

The following are in scope:
- Command injection via runbook execution
- Path traversal in file loading (SLO definitions, runbooks, config)
- Credential exposure in logs or output
- Dependency vulnerabilities

### Out of Scope

- Issues in third-party dependencies (report to upstream)
- Denial of service via CLI usage (local tool)
- Social engineering

## Security Best Practices

When using SRE Toolkit in production:

1. **Credentials:** Use environment variables (`SRE_TOOLKIT_*`) for secrets, never put them in config files committed to source control
2. **Runbooks:** Always review runbooks before enabling `--allow-shell` — this flag permits arbitrary shell command execution
3. **File Permissions:** Ensure `~/.sre-toolkit/` has restricted permissions (`chmod 700`)
4. **Updates:** Keep the toolkit updated to receive security patches
