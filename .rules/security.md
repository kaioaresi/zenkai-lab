# Security Rules

- Do not commit real secrets, tokens, private keys, account IDs, or credentials.
- Use placeholders for credentials in training material.
- Do not add commands that encourage unsafe production operations without warnings and scope.
- For AI security material, distinguish prompt injection, data exfiltration, tool misuse, and access-control risks.
- For labs using auth, rate limiting, tenancy, Redis, Docker, or databases, keep examples local and non-secret by default.
- Do not introduce external network dependencies into labs unless documented and necessary.
- Review generated PDFs and docs for accidental sensitive data before committing.
