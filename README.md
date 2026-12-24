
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

## Writing

### How much detail to include

Be exact about what developers write code against: CLI commands, API fields, SDKs, file formats, limits and errors.

For the dashboard, say what the feature is for, where to start, and what the reader can't see on screen: prerequisites, limits, consequences, permissions and anything irreversible. Leave out what the dashboard shows, asks for or prevents by itself.

Test: if the reader would find out just by clicking, cut it. For example, write "click **Deploy**" and stop there. The dashboard asks for the device name when it's needed, so don't explain that, or that **Skip deploy confirmation** turns it off.

## Images

Pages show images from `https://assets.mirurobotics.com`, and images are never committed to `main`. To add one to a PR on branch `<branch>`, reference its final URL in the page, such as `https://assets.mirurobotics.com/docs/images/sso/setup.png`, and push the image at its path under that URL (`docs/images/sso/setup.png`) to a branch named `images/<branch>` that holds only images (`git add --force`, since `images/` folders are ignored). Push it before the PR branch: the preview and the CI check read it on each PR push. Images are PNG, JPEG, GIF, WebP, SVG or MP4 files.

The PR's Mintlify preview is built from a generated `preview/<branch>` that serves those images from the repo. CI checks that each new URL is still free and that a line the PR adds uses each staged image. When the PR closes, both branches are deleted, and if it merged, the `Publish images` workflow first uploads the images to R2. Published images are never overwritten: to change one, add a version to its name, such as `setup.v2.png`.

A PR into another PR's branch works the same way. When it merges, its images branch is merged into the base PR's images branch. The base PR's checks start on that merge too, often before the images move, so re-run its `check-images` and Preview runs if they report missing images.

### Choosing screenshots

Add a screenshot only when it helps the reader more than the text does, such as showing where to find a button or menu. Once the reader has opened a dialog and the remaining steps are simple, describe them in text instead.

Frame a screenshot tightly around what the step is about, so it takes up little vertical space on the page. An image is scaled to the page width, so a small dialog cropped to its edges looks oversized. If it can't be framed well, leave it out.

## Dependency audit

CI runs `./scripts/audit.sh` (`pnpm audit`). It covers the packages in `pnpm-lock.yaml`: `cspell`, the ESLint, MDX and `tstools` lint tooling, and the `mint` CLI's install-time dependencies. Since `mint` 4.3, the CLI bundles or fetches its preview and validation tooling at runtime, so the audit and `pnpm.overrides` no longer reach it. Fix advisories with `pnpm.overrides` in `package.json`. Ignore an advisory in `pnpm.auditConfig.ignoreCves` (or `ignoreGhsas` when it has no CVE) only when no patched release exists that its dependents can use, and record it below.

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
