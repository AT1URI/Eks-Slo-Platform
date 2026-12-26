# Security Policy

## Reporting a vulnerability

Please do not open a public issue for a security vulnerability.

Report it privately through GitHub's private vulnerability reporting for
this repository: go to the repository's **Security** tab and choose
**Report a vulnerability**. Include a description, reproduction steps, the
affected component (backend, frontend, operator, infra, or deploy manifests),
and the potential impact.

If private vulnerability reporting is unavailable to you, open a GitHub issue
titled "Security contact request" **without any vulnerability details**, and
the maintainer will arrange a private channel.

## Scope

Reports are especially welcome for: IAM/Pod Identity and External Secrets
configuration, RDS network exposure, Argo CD/Rollouts and `slo-guard-operator`
authorization, Kyverno/Cosign policy bypasses, container privilege issues, and
secrets handling in CI.

## Disclosure

Please allow reasonable time for a fix before public disclosure. There is no
bug-bounty program for this project.
