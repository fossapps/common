# Security Policy

## Supported Versions

Only the latest release is supported. Security issues are fixed forward: the fix goes into a new release, and is never backported to older ones.

| Version | Supported |
| ------- | --------- |
| [Latest release](https://github.com/fossapps/common/releases/latest) | :white_check_mark: |
| Anything older | :x: |

To get security fixes, upgrade to the latest release:

```bash
go get github.com/fossapps/common@latest
```

If a fix needs a breaking change, it may only be available in a new major version.

## Reporting a Vulnerability

**Please don't report vulnerabilities in public issues, pull requests or discussions.**

[Report it privately on GitHub](https://github.com/fossapps/common/security/advisories/new) instead. Include:

- The affected package and version
- What an attacker could do, and under what conditions
- Steps or code to reproduce the problem
- A suggested fix, if you have one

Check that the problem still exists in the latest release before reporting it.

### What to expect

We'll reply in the private report, and may ask for more details there.

- **If the report is accepted,** we'll fix the problem in a new release, then publish a security advisory that credits you, unless you'd rather not be named. Please keep the details private until then.
- **If the report is declined,** we'll explain why. You're then welcome to open a public issue if it's still worth fixing as an ordinary bug.

This project is maintained on a best-effort basis, so we can't promise a fixed response time.

If the vulnerability is in a dependency, report it to that project. Let us know too if this project needs to do more than upgrade to the fixed version.
