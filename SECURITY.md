# Security policy

## Supported versions

The latest release receives fixes. Older releases are not patched unless the issue is severe and the fix applies cleanly.

## Reporting a vulnerability

Report privately through GitHub's [security advisory form](https://github.com/luandnh/kiro-imefix/security/advisories/new). Please do not open a public issue for a vulnerability.

Include what you need to describe the problem: the version (`kiro-imefix --kiro-imefix-version`), the operating system, a description of the impact, and the smallest reproduction you have. A proof of concept is welcome.

This is a small project maintained in spare time, so expect a first reply within about a week. If the report is valid, the fix and the advisory are published together, and you are credited unless you ask otherwise.

## Scope

kiro-imefix handles terminal input, which means it handles keystrokes. Two properties are worth keeping in mind when assessing a report:

- **The debug log is sensitive.** `KIRO_IMEFIX_DEBUG` writes every byte read from stdin, including passwords typed into the wrapped program, to a file created with mode 0600. Logging is off unless the variable is set. A report about the log leaking without `KIRO_IMEFIX_DEBUG` being set, or about the file being created with looser permissions, is in scope.
- **The wrapped program runs with your user's privileges.** kiro-imefix does not sandbox it, drop privileges, or filter its environment. Anything the child can do, it could already do without kiro-imefix.

kiro-imefix opens no network connections and reads no configuration files. Vulnerabilities in dependencies (`github.com/creack/pty`, `golang.org/x/term`, `golang.org/x/sys`) should be reported upstream as well; a notice here is still appreciated so the dependency can be bumped.

Out of scope: denial of service through a very large paste, which is bounded by the terminal and the wrapped program; and behaviour that requires an attacker to already control your terminal or your environment.
