# Security Policy

## Supported Versions

This section provides information about which versions of Hanuman-Recon are currently being supported with security updates.

| Version | Supported          | Security Updates |
|---------|--------------------|------------------|
| 1.0.x  | :white_check_mark: | Yes              |
| < 1.0   | :x:                | No               |

## Reporting a Vulnerability

The Hanuman-Recon team takes security vulnerabilities seriously. We appreciate your efforts to responsibly disclose your findings.

### How to Report

**Please do NOT report security vulnerabilities through public GitHub issues.**

Instead, please send an email to: **security@hanuman-recon.org**

If you do not receive a response within 48 hours, please follow up via email again. If you still don't receive a response, you may reach out to one of the project maintainers directly.

### What to Include

Please include the following information in your report:

- **Type of issue** (e.g., buffer overflow, SQL injection, cross-site scripting, etc.)
- **Full paths of source file(s) related to the manifestation of the issue**
- **Location of the affected source code** (tag/branch/commit or direct URL)
- **Special configuration required to reproduce the issue**
- **Step-by-step instructions to reproduce the issue**
- **Proof-of-concept or exploit code** (if possible)
- **Impact of the issue** (including potential for data compromise, system compromise, etc.)
- **Whether the vulnerability can be exploited anonymously or requires authentication**

### Security Best Practices

Hanuman-Recon is designed as a **defensive security tool only**. The tool includes several security measures:

- **Input validation and sanitization** for all user inputs
- **Rate limiting** to prevent abuse
- **Safe handling** of untrusted network data
- **No execution** of code from scan results
- **Local-first data storage** with no external telemetry
- **Audit logging** of all scan activities

### Responsible Disclosure Process

1. **Acknowledgment**: We will acknowledge receipt of your vulnerability report within 48 hours
2. **Assessment**: We will assess the vulnerability and determine its severity within 7 business days
3. **Remediation**: We will work on a fix and aim to release a patch within 30 days for critical vulnerabilities
4. **Coordination**: We will coordinate the public disclosure of the vulnerability with you
5. **Credit**: With your permission, we will credit you in the security advisory

### Security Response Timeline

- **Critical vulnerabilities**: Patch within 7 days
- **High severity vulnerabilities**: Patch within 14 days
- **Medium severity vulnerabilities**: Patch within 30 days
- **Low severity vulnerabilities**: Patch within 90 days

### Security Features

Hanuman-Recon includes the following security features:

- **Network Safety**: All scanning operations use safe, non-destructive techniques
- **Data Protection**: All data is stored locally by default
- **Access Control**: Optional authentication and authorization
- **Audit Trail**: Complete logging of all scanning activities
- **Memory Safety**: Written in Go with memory safety guarantees
- **Input Validation**: Comprehensive input validation and sanitization

### Threat Model

Hanuman-Recon is designed to protect against:

- **Code injection attacks** through input validation
- **Data exfiltration** through local-first storage
- **Denial of service** through rate limiting
- **Privilege escalation** through minimal privilege design
- **Information disclosure** through secure defaults

### Security Advisories

We will publish security advisories for fixed vulnerabilities on GitHub. Each advisory will include:

- CVE identifier (if applicable)
- Severity rating
- Affected versions
- Fixed versions
- Detailed description
- Mitigation steps

### Third-Party Dependencies

We regularly audit and update third-party dependencies to ensure they do not introduce security vulnerabilities. All dependencies are listed in `go.mod` with version pinning.

### Security Best Practices for Users

To use Hanuman-Recon securely:

1. **Authorized Use Only**: Only scan systems you own or have explicit permission to test
2. **Keep Updated**: Always use the latest version of Hanuman-Recon
3. **Network Isolation**: Consider running in an isolated environment
4. **Review Configuration**: Review and understand all configuration options
5. **Monitor Logs**: Regularly review scan logs for unusual activity
6. **Secure Storage**: Protect scan results and configuration files appropriately

### Legal and Ethical Usage

Hanuman-Recon is intended for:

- **Authorized security testing** on systems you own or have permission to test
- **Educational purposes** and security research
- **Network administration** and security monitoring
- **Compliance testing** and security assessments

**Prohibited uses** include:

- Unauthorized scanning of networks or systems
- Malicious activities or cybercrime
- Violation of applicable laws or regulations
- Harassment or targeting of individuals or organizations

Users are responsible for complying with all applicable laws and regulations.

### Security Questions

If you have any questions about this security policy or believe you've discovered a security vulnerability, please don't hesitate to contact us at **security@hanuman-recon.org**.

Thank you for helping keep Hanuman-Recon and its users safe!