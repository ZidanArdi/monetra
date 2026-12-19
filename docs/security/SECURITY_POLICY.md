# MONETRA Security Policy

## 1. Core Principles

MONETRA processes personal finance intelligence. Protecting user financial data, credentials, and release signing keys is mandatory across all phases.

## 2. Secrets & Credential Hygiene

- **Never commit secrets:** `.env`, API keys, JWT secrets, database passwords, OAuth tokens, GitHub PATs, private keys (`.pem`, `.key`, `.p12`), service account JSON files, or Android keystores (`.jks`, `.keystore`, `key.properties`) must **never** be committed to Git.
- **Template only:** `.env.example` may contain placeholder values only.
- **CI/CD Secrets:** Production and release signing credentials must be stored exclusively in **GitHub Secrets** (and protected **GitHub Environments** for production).
- **Fork PR Protection:** CI workflows must never expose repository secrets to pull requests originating from forks.

## 3. Financial Data & PII Protection

- **Zero real financial data in repo:** Never commit real bank statements, account numbers, balances, transactions, or personally identifiable financial information (PII) in source code, tests, fixtures, logs, or documentation.
- **Synthetic test data only:** All automated tests and fixtures must use clearly synthetic, anonymized sample data.

## 4. Reporting & Remediation

If a secret or sensitive artifact is accidentally committed:
1. Stop immediately and notify the Product Owner.
2. Revoke and rotate the exposed credential.
3. Scrub Git history before any public push (or rotate immediately if already pushed).
