# PersianSocks Android 0.32.0

- Expanded the built-in source catalog from 41 to 74 entries, retaining all previous sources.
- Removed the 20-source cap on custom feeds and deduplicated matching URL/protocol pairs.
- Added SOCKS4 and SOCKS4a TCP support in discovery, parsing, proxy negotiation and filtering.
- SOCKS4 does not support UDP or encrypted-to-proxy connections. HTTPS certificate verification remains enabled.
- Public proxy feeds are untrusted candidates; the application must verify connectivity before treating any endpoint as healthy.

The original release certificate is required for installation over previous versions.
