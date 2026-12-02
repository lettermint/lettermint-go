# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## v3.4.0 - 2026-12-02

### What's Changed

* ci: bump actions/create-github-app-token from 3.3.0 to 3.4.0 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/51
* ci: bump stefanzweifel/changelog-updater-action from 1.12.0 to 1.13.3 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/50
* ci: add a ci job that sums up the pull request checks by @bjarn in https://github.com/lettermint/lettermint-go/pull/52
* feat: update Team API tokens by @bjarn in https://github.com/lettermint/lettermint-go/pull/53
* feat: add DKIM upgrade and key rotation for domains by @bjarn in https://github.com/lettermint/lettermint-go/pull/54
* feat: manage the custom tracking domain of a project by @bjarn in https://github.com/lettermint/lettermint-go/pull/55
* feat: support inbound malware quarantine, unmatched action and complaint rate by @bjarn in https://github.com/lettermint/lettermint-go/pull/57
* feat: manage the inbound rules of a route by @bjarn in https://github.com/lettermint/lettermint-go/pull/58

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v3.3.0...v3.4.0

## v3.3.0 - 2026-10-30

### What's Changed

* feat: add the inbound.rejected webhook event by @bjarn in https://github.com/lettermint/lettermint-go/pull/46
* feat: manage project API tokens by @bjarn in https://github.com/lettermint/lettermint-go/pull/47
* feat: manage team API tokens by @bjarn in https://github.com/lettermint/lettermint-go/pull/48

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v3.2.0...v3.3.0

## v3.2.0 - 2026-10-23

### What's Changed

* feat: add messages resend by @bjarn in https://github.com/lettermint/lettermint-go/pull/37
* feat: add per-email idempotency keys to batch send by @bjarn in https://github.com/lettermint/lettermint-go/pull/38
* ci: bump actions/create-github-app-token from 3.2.0 to 3.3.0 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/41
* feat: add webhook delivery retry by @bjarn in https://github.com/lettermint/lettermint-go/pull/40
* feat: add team invites by @bjarn in https://github.com/lettermint/lettermint-go/pull/42
* feat: add team role management by @bjarn in https://github.com/lettermint/lettermint-go/pull/43
* feat: add team member removal and a project filter for the member list by @bjarn in https://github.com/lettermint/lettermint-go/pull/44

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v3.1.0...v3.2.0

## v3.1.0 - 2026-10-11

### What's Changed

* feat: add AnalyticsPages, RetryAfter on server errors and the latest API types by @bjarn in https://github.com/lettermint/lettermint-go/pull/36

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v3.0.0...v3.1.0

## v3.0.0 - 2026-10-04

### What's Changed

* feat(webhooks)!: add Basic Auth fields and safe read flags by @bjarn in https://github.com/lettermint/lettermint-go/pull/34
* feat!: Lettermint Go SDK v3 by @bjarn in https://github.com/lettermint/lettermint-go/pull/35

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v2.7.0...v3.0.0

## v2.7.0 - 2026-10-01

### What's Changed

* Use the SDK release bot for changelog updates by @bjarn in https://github.com/lettermint/lettermint-go/pull/28
* ci: bump actions/create-github-app-token from 2.2.2 to 3.2.0 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/29
* Read the release bot identity from GitHub by @bjarn in https://github.com/lettermint/lettermint-go/pull/30
* feat(api): add sandbox delivery contracts by @bjarn in https://github.com/lettermint/lettermint-go/pull/31
* feat(api): add analytics and project report forwarding by @bjarn in https://github.com/lettermint/lettermint-go/pull/32
* fix(types): expose nullable inbound route domains by @bjarn in https://github.com/lettermint/lettermint-go/pull/33

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v2.6.0...v2.7.0

## v2.6.0 - 2026-09-14

### What's Changed

* feat: add typed message tags by @bjarn in https://github.com/lettermint/lettermint-go/pull/26
* chore: add all team as code owners by @bjarn in https://github.com/lettermint/lettermint-go/pull/27

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v2.5.0...v2.6.0

## v2.5.0 - 2026-09-05

### What's Changed

* feat(api): support quarantined inbound message processing by @bjarn in https://github.com/lettermint/lettermint-go/pull/25

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v2.4.1...v2.5.0

## v2.4.1 - 2026-08-29

### What's Changed

* fix: add /v2 suffix to Go module path so v2 tags resolve by @bjarn in https://github.com/lettermint/lettermint-go/pull/24

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v2.4.0...v2.4.1

## v2.4.0 - 2026-08-27

### What's Changed

* feat(api): support scheduled message delivery by @bjarn in https://github.com/lettermint/lettermint-go/pull/22

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v2.3.0...v2.4.0

## v2.3.0 - 2026-08-19

### What's Changed

* feat(api): support message tags and disposable email suppression by @bjarn in https://github.com/lettermint/lettermint-go/pull/21

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v2.2.0...v2.3.0

## v2.2.0 - 2026-08-13

### What's Changed

* ci: bump actions/setup-go from 6 to 7 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/19
* feat(api): add team RBAC and complete email delivery options by @bjarn in https://github.com/lettermint/lettermint-go/pull/20

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v2.1.0...v2.2.0

## v2.1.0 - 2026-07-07

### What's Changed

* chore: update README for v2 API by @bjarn in https://github.com/lettermint/lettermint-go/pull/15
* ci: bump codecov/codecov-action from 6 to 7 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/16
* ci: bump actions/checkout from 6 to 7 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/17
* feat: add route settings, webhook auto-reply events, and blocked file types by @bjarn in https://github.com/lettermint/lettermint-go/pull/18

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v2.0.0...v2.1.0

## v2.0.0 - 2026-05-11

### What's Changed

* feat: add Lettermint Team API support by @bjarn in https://github.com/lettermint/lettermint-go/pull/14

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v1.1.1...v2.0.0

## v1.1.1 - 2026-05-05

### What's Changed

* ci: bump dependabot/fetch-metadata from 3.0.0 to 3.1.0 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/12
* feat: add request body size limit for webhook verification by @bjarn in https://github.com/lettermint/lettermint-go/pull/13

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v1.1.0...v1.1.1

## v1.1.0 - 2026-04-03

### What's Changed

* chore: add Discord badge to README.md by @bjarn in https://github.com/lettermint/lettermint-go/pull/6
* ci: bump codecov/codecov-action from 4 to 5 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/2
* ci: bump stefanzweifel/git-auto-commit-action from 5 to 7 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/3
* ci: bump actions/checkout from 4 to 6 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/4
* ci: bump actions/setup-go from 5 to 6 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/5
* ci: bump dependabot/fetch-metadata from 2.4.0 to 2.5.0 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/7
* ci: bump dependabot/fetch-metadata from 2.5.0 to 3.0.0 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/11
* ci: bump codecov/codecov-action from 5 to 6 by @dependabot[bot] in https://github.com/lettermint/lettermint-go/pull/10
* fix: changes the expected type for timestamp in the webhook payload to RFC 3339 by @joesiltberg in https://github.com/lettermint/lettermint-go/pull/9

### New Contributors

* @dependabot[bot] made their first contribution in https://github.com/lettermint/lettermint-go/pull/2
* @joesiltberg made their first contribution in https://github.com/lettermint/lettermint-go/pull/9

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v1.0.1...v1.1.0

## v1.0.1 - 2025-12-23

### What's Changed

* feat: enhance User-Agent header with runtime version by @bjarn in https://github.com/lettermint/lettermint-go/pull/1

### New Contributors

* @bjarn made their first contribution in https://github.com/lettermint/lettermint-go/pull/1

**Full Changelog**: https://github.com/lettermint/lettermint-go/compare/v1.0.0...v1.0.1

## v1.0.0 - 2025-12-23

**Full Changelog**: https://github.com/lettermint/lettermint-go/commits/v1.0.0

## [Unreleased]

## [1.0.0] - TBD

### Added

- Initial release of the Lettermint Go SDK
- Email sending with fluent builder interface
- Support for HTML and plain text emails
- CC, BCC, and Reply-To support
- File attachments with inline embedding support
- Custom headers, metadata, and tags
- Idempotency key support
- Webhook signature verification with HMAC-SHA256
- Timestamp tolerance validation for webhooks
- Comprehensive error types with `errors.Is()` / `errors.As()` support
- Functional options for client configuration
- Context support for request cancellation and timeouts
