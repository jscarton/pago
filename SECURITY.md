# Security Policy

## Supported Versions

We release patches for security vulnerabilities in the following versions:

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | :white_check_mark: |
| < 1.0   | :x:                |

## Reporting a Vulnerability

We take security bugs seriously. We appreciate your efforts to responsibly disclose your findings, and will make every effort to acknowledge your contributions.

### How to Report

Please report security vulnerabilities by emailing security@example.com (replace with actual email).

**Please do not report security vulnerabilities through public GitHub issues.**

### What to Include

When reporting a vulnerability, please include:

- A description of the vulnerability
- Steps to reproduce the issue
- The potential impact of the vulnerability
- Any suggested fixes or mitigations

### Response Timeline

- We will acknowledge receipt of your report within 48 hours
- We will provide a detailed response within 7 days
- We will keep you informed of our progress throughout the process

### Security Considerations

This project handles database connections and API requests. Please pay special attention to:

- SQL injection vulnerabilities
- Authentication and authorization bypasses
- Information disclosure through error messages
- Cross-site scripting (XSS) in API responses
- Insecure direct object references

### Security Best Practices

When using this library:

1. **Always use parameterized queries** - Never concatenate user input directly into SQL queries
2. **Validate input** - Ensure all input is properly validated and sanitized
3. **Use HTTPS** - Always use secure connections in production
4. **Limit database permissions** - Use the principle of least privilege for database users
5. **Monitor logs** - Keep an eye on application logs for suspicious activity
6. **Keep dependencies updated** - Regularly update dependencies to get security patches

### Security Features

This project includes several security features:

- Input validation and sanitization
- SQL injection prevention through parameterized queries
- CORS middleware for cross-origin request handling
- Non-root user execution in Docker containers
- Security scanning in CI/CD pipeline

### Disclosure Policy

- We will credit you for the discovery (unless you prefer to remain anonymous)
- We will not take legal action against researchers who discover and report vulnerabilities responsibly
- We will work with you to understand and resolve the issue quickly

Thank you for helping keep Pago and its users safe!
