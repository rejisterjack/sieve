# Sieve security policy

[Submit a private vulnerability report](https://github.com/rejisterjack/sieve/security/advisories/new) to the maintainers. Keep the details out of public issues and pull requests while the problem is under review.

## When to report privately

Required logging silently drops events or a request discloses another user’s input. These are examples of potential security issues. If you are uncertain about the impact, use the private channel.

## What to include

- The affected version or commit, operating environment and relevant settings.
- What access you already had, what you expected and what happened.
- Minimal steps using synthetic data on a system you control, plus any known mitigation.

Exclude raw production prompts, customer inputs, log files, callback URLs, authentication headers and proprietary instructions. If a real credential was exposed, revoke or rotate it and remove the sensitive material from any shared logs.

## Safe operation

Treat classification as one layer of defense. Keep raw-input logging off unless required, protect retained logs and use a local webhook receiver for tests.

For ordinary defects, use the [support guide](SUPPORT.md). Include the affected release even when you tested the latest commit, so maintainers can assess which versions need attention.
