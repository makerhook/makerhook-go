# Security Policy

## Supported versions

Security fixes are released for the latest published version of the Makerhook Go SDK.

## Reporting a vulnerability

Please do not report security vulnerabilities through public GitHub issues.

Email **contact@makerhook.com** with a description of the issue, the affected version, and steps to reproduce. We acknowledge reports within three business days and keep you informed until the issue is resolved.

## Handling API keys

- Keep your Makerhook API key out of source control. Load it from the `MAKERHOOK_API_KEY` environment variable or a secret manager.
- Rotate the key from the [Makerhook dashboard](https://makerhook.com/en/account/mcp) if you believe it was exposed.
