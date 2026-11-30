---
name: local-registry
description: End-to-end workflow for testing a shared package locally via Verdaccio in a consumer application. Use when instructed to test a locally published package in another local app using Verdaccio.
allow_implicit_invocation: false
---

# Local Registry Testing Workflow

Publish a package from `vendor` to local Verdaccio and test it in a local consumer app. Assume NPM is the package manager.

## Preflight

Verify before changing files:

- Package path is inside `vendor/packages/public/` or `vendor/packages/private/`.
- Package `package.json` exists and has `name` and `version`.
- Consumer app path exists.
- Consumer app `package.json` directly lists the package in `dependencies` or `devDependencies`.
- Working tree changes are understood. Do not overwrite unrelated user changes.

Stop if any check fails.

## Stop Conditions

Stop and report the blocker when:

- Package path, consumer path, or target package name is missing or ambiguous.
- The consumer only receives the package transitively.
- Verdaccio is not running and the user did not ask to start it.
- The selected local version already exists in Verdaccio.
- Publish, pack, install, build, or tests fail without a clear local fix.
- Required cleanup would remove or overwrite user changes.

## Verdaccio

Use `http://localhost:4873` exactly. Do not substitute `127.0.0.1`: Verdaccio may listen only on
IPv6 loopback (`::1`), which `localhost` resolves correctly.

- Check: `curl -fsS http://localhost:4873 | grep -qi verdaccio`
- Start only when appropriate: `npx verdaccio --listen 4873`
- If publish auth fails, add a local Verdaccio user with `npm adduser --registry=http://localhost:4873`.
- Check existing versions: `npm view <package-name> versions --registry=http://localhost:4873 --@vendor:registry=http://localhost:4873`

Use both registry flags for every scoped package command. A consumer or workspace `.npmrc` may
otherwise redirect `@vendor` back to the production registry.

## Publish Path

Prefer registry publish over tarball install.

1. Choose a unique local prerelease version: `<current-version>-local.N`.
2. Update only the package `version`.
3. Publish from the package directory:
   `npm publish --registry=http://localhost:4873 --@vendor:registry=http://localhost:4873`
4. In the consumer app, set `.npmrc`:
   `@vendor:registry=http://localhost:4873/`
5. Install the exact local package spec:
   `npm install <package-name>@<local-version> --registry=http://localhost:4873 --@vendor:registry=http://localhost:4873`
6. Verify the installed package resolves to the local version.

Do not edit `publishConfig` unless package tooling requires it. If added temporarily, restore the exact previous state.

## Tarball Fallback

Use only when Verdaccio publish is blocked.

1. Run `npm pack` in the package directory.
2. Install the generated `.tgz` in the consumer app with `npm install <path-to-tgz>`.
3. Keep the tarball path visible in the report.
4. Delete generated `.tgz` files during cleanup.

## Hooks

Inspect install hooks before changing them. Modify or bypass hooks only if they overwrite registry configuration. Restore the exact previous hook state.

## Verify

Run the smallest useful validation set:

- Install completed with the local artifact.
- Lockfile changed as expected.
- Relevant lint, build, or tests pass.
- The consumer behavior under test uses the local package.

## Cleanup

Before finishing or committing:

- Restore package `version` unless the user wants to keep the local version.
- Remove temporary `publishConfig`, `.npmrc`, hook, dependency, and lockfile changes unless the user wants to keep the test wiring.
- Delete generated `.tgz` files.
- Preserve unrelated user changes.
- Report changed files, validation commands, and cleanup status.
