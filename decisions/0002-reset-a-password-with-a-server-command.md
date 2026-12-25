---
status: accepted
date: 2026-12-25
---

# Reset a password with a server command

## Context

An owner who forgot the password, or lost the second factor with all recovery codes, has no way back into the account. The application sends no mail. Sign-up does not check that a person owns the email address.

## Options

- **Reset by mail.** Owners help themselves. It needs a mail server, a table of reset tokens, API operations and pages. It would hand an account with a mistyped or foreign address to whoever reads that mailbox.
- **Server command.** The operator acts for every locked-out owner. It needs no new setting and lets nobody in who does not already reach the database.
- **What the command gives out.** A generated password, a link that expires, or a password that the operator types. The link needs a table, an operation and a page. A typed password can be weak.

## Decision

- The server has the command `reset-password [--remove-second-factor] <email>`. It sets a generated password and prints it once on the standard output, never in the log.
- It ends every session and revokes every API token of the account, because the old password may be known to somebody else.
- The second factor and its recovery codes stay unless the flag is set.
- It also works for an account that has no password. The link to the provider stays.

## Consequences

- The operator checks who asks. The command cannot.
- The operator knows the password until the owner changes it, and nothing forces the change.
- With a required claim for the provider, an account that gets a password can sign in without that claim. Only the operator can open this way.
- The command and its flag are a public interface. A reset by mail can be added later in a record of its own.
