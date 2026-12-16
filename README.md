
### Agent Updates
- Supported Versions
- Device API Version Matrix
- Changelog

### Platform API Updates
- Supported Versions
- Platform API Reference
- SDK Compatibility Matrix
- "latest" API component
- Changelog

### Device API Updates
- Supported Versions
- Device API Reference
- SDK Compatibility Matrix
- "latest" API component
- Changelog

## Images

Pages show images from `https://assets.mirurobotics.com`. To add one, commit it under `assets/docs/` at the path it is served from: `assets/docs/v04/images/sso/setup.png` is served at `https://assets.mirurobotics.com/docs/v04/images/sso/setup.png`. Images are PNG, JPEG, GIF or WebP.

Nothing is uploaded before review. The PR's Mintlify preview is built from a generated `preview/<branch>` branch that serves the new images from the repo, and the `Upload images` workflow uploads them on merge to `main`. Published images are never overwritten: to change one, add it under a new name. CI checks this on the PR.

## Dependency audit

CI runs `./scripts/audit.sh` (`pnpm audit`). It covers the packages in `pnpm-lock.yaml`: `cspell`, the ESLint and MDX lint tooling, and the `mint` CLI's install-time dependencies. Since `mint` 4.3, the CLI bundles or fetches its preview and validation tooling at runtime, so the audit and `pnpm.overrides` no longer reach it. Fix advisories with `pnpm.overrides` in `package.json`. Ignore an advisory in `pnpm.auditConfig.ignoreCves` (or `ignoreGhsas` when it has no CVE) only when no patched release exists that its dependents can use, and record it below.

### Ignored advisories

None.

### Overrides past a dependent's range

These overrides force a version outside the range the packages using them ask for, because no patched release exists in the requested range. Only local tooling uses them.

| Override | Dependents ask for | Remove when |
|----------|--------------------|-------------|
| `sharp` `>=0.35.5` | `0.33.5` (@mintlify/cli) | `@mintlify/cli` accepts a patched sharp |
| `minimatch` `>=11.0.10` | `^9` (@npmcli/map-workspaces) | `@npmcli/map-workspaces` accepts minimatch 11 |
| `glob` `>=14.0.2` | `^10` (unified-engine via eslint-plugin-mdx, @npmcli packages) | Those packages accept glob 14 |

To check whether an ignore still applies, temporarily remove it and run `./scripts/audit.sh`.
