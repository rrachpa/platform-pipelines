# Versioning

The templates are versioned like a library, using semantic versioning.

| Change | Example | Version bump |
| --- | --- | --- |
| Bug fix, action pin update | Fix coverage parsing | Patch: `v1.2.3` → `v1.2.4` |
| New optional input or output | Add `build-args` | Minor: `v1.2.4` → `v1.3.0` |
| Removed or renamed input, new required permission, stricter default gate | Default `fail-on-severity` to `HIGH` | Major: `v1` → `v2` |

## How consumers pin

- `@v1` — recommended. Gets fixes and new features, never breaking changes.
- `@v1.3.0` — exact version, for services that want to upgrade deliberately.
- `@<commit sha>` — strongest guarantee; pair with Dependabot.

## How to release

```bash
git tag -a v1.3.0 -m "v1.3.0"
git push origin v1.3.0
```

The [release workflow](../.github/workflows/release.yml) creates the GitHub
release with generated notes and moves the `v1` tag to the new commit.

## Breaking changes

Ship them as `v2` and keep fixing `v1` for a published deprecation window, so
teams can upgrade on their own schedule. Announce the window in the release
notes and in each service's pipeline summary.
