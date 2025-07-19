# Security Policy

## Supported Versions

We provide security updates for the following versions:

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | :white_check_mark: |

## Reporting a Vulnerability

We take security vulnerabilities seriously. If you discover a security vulnerability, please follow these steps:

### How to Report

1. **Do NOT** create a public GitHub issue for security vulnerabilities
2. Send an email to the project maintainers with:
   - A clear description of the vulnerability
   - Steps to reproduce the issue
   - Potential impact assessment
   - Any suggested fixes (optional)

### What to Expect

- **Acknowledgment**: We will acknowledge receipt of your report within 48 hours
- **Initial Assessment**: We will provide an initial assessment within 7 days
- **Progress Updates**: We will keep you informed of progress at least every 14 days
- **Resolution**: We aim to resolve critical vulnerabilities within 30 days

### Disclosure Timeline

- We will work with you to understand and verify the vulnerability
- Once fixed, we will coordinate disclosure timing with you
- We prefer responsible disclosure after users have had time to update
- You will be credited for the discovery (unless you prefer to remain anonymous)

## Security Considerations

### API Token Security

This tool handles Zendesk API tokens which provide access to your help center data:

- **Never commit API tokens to version control**
- Use environment variables or secure configuration management
- Rotate tokens regularly according to your organization's policy
- Limit token permissions to minimum required access

### Data Protection

- Downloaded PDF files may contain sensitive customer information
- Ensure appropriate access controls on output directories
- Consider encryption for stored PDF files in sensitive environments
- Follow your organization's data retention policies

### Network Security

- Tool makes HTTPS requests to Zendesk APIs
- TLS verification is enabled by default - do not disable
- Review proxy settings in corporate environments
- Monitor network traffic in sensitive environments

### Dependencies

We regularly monitor and update dependencies for security vulnerabilities:

- Go standard library security updates
- Third-party dependency security scanning
- Automated dependency update pull requests
- Security-focused code review process

### Build Security

- Official releases are built on trusted CI infrastructure
- Release binaries include checksums for verification
- Source code is publicly auditable
- No obfuscation or binary-only components

## Best Practices for Users

1. **Token Management**:
   - Use dedicated service accounts for API access
   - Implement token rotation policies
   - Monitor API usage for unusual patterns

2. **Environment Security**:
   - Run in isolated environments when processing sensitive data
   - Use appropriate file system permissions
   - Consider containerization for additional isolation

3. **Data Handling**:
   - Review downloaded content before sharing
   - Implement appropriate data classification
   - Follow organizational data handling policies

4. **Updates**:
   - Keep the tool updated to latest version
   - Monitor security announcements
   - Test updates in non-production environments first

## Security Testing

We employ multiple security testing approaches:

- Static code analysis with security-focused linters
- Dependency vulnerability scanning
- Manual security code review
- Regular security assessments

## Contact Information

For security-related questions or concerns:

- Create a private issue or discussion for non-sensitive questions
- Review existing security documentation and guidelines
- Check the changelog for security-related updates

Thank you for helping keep this project secure!