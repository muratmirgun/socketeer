# GitHub Actions Workflows

This document provides a quick reference for all GitHub Actions workflows in this repository.

## Workflow Files

### Core Workflows

| Workflow | File | Trigger | Purpose |
|----------|------|---------|---------|
| Build and Test | `build.yml` | Push, PR | Lint, test, and build on multiple platforms |
| Lint | `lint.yml` | Push, PR | Code quality checks with golangci-lint |
| Tests | `test.yml` | Push, PR | Comprehensive test suite (unit, integration, CLI) |
| Coverage | `coverage.yml` | Push, PR | Code coverage reporting and analysis |

### Release Workflows

| Workflow | File | Trigger | Purpose |
|----------|------|---------|---------|
| Release | `release.yml` | Tag `v*` | Create production releases |
| Pre-release | `pre-release.yml` | Tag `v*-beta.*`, `v*-rc.*`, `v*-alpha.*` | Create pre-releases |
| Release Validation | `release-validation.yml` | Release published | Validate release artifacts |
| Changelog | `changelog.yml` | Push to main, Manual | Update CHANGELOG.md |

## Workflow Details

### Build and Test (`build.yml`)

**Jobs**:
1. **lint**: Runs golangci-lint and checks code formatting
2. **test**: Runs unit tests on Go 1.23.x and 1.24.x
3. **integration-test**: Runs integration tests
4. **build**: Builds binaries for Linux, macOS, and Windows
5. **snapshot**: Creates snapshot releases (main branch only)

**Artifacts**:
- Coverage reports
- Build binaries for each platform
- Snapshot distribution (main branch)

### Lint (`lint.yml`)

**Jobs**:
1. **golangci**: Runs golangci-lint with custom configuration
2. **format**: Checks gofmt and goimports formatting
3. **vet**: Runs go vet for static analysis

### Tests (`test.yml`)

**Jobs**:
1. **unit-tests**: Runs unit tests with race detection and coverage
2. **integration-tests**: Runs integration tests with tags
3. **cli-tests**: Tests CLI commands on all platforms
4. **test-summary**: Aggregates and reports test results

**Features**:
- Test result publishing with EnricoMi/publish-unit-test-result-action
- JUnit report generation
- Coverage artifact upload

### Coverage (`coverage.yml`)

**Jobs**:
1. **coverage**: Generates coverage reports and uploads to Codecov/Coveralls
2. **package-coverage**: Analyzes per-package coverage

**Features**:
- HTML coverage report generation
- Coverage summary in PR comments
- Coverage threshold checking (75% minimum)
- Codecov and Coveralls integration

### Release (`release.yml`)

**Jobs**:
1. **test**: Pre-release test validation
2. **release**: Creates GitHub release with GoReleaser
3. **docker**: Builds and pushes Docker images to GHCR
4. **announce**: Posts release announcement

**Artifacts**:
- Multi-platform binaries (Linux, macOS, Windows)
- Docker images
- Checksums
- Release archives

### Pre-release (`pre-release.yml`)

Similar to release workflow but marks releases as pre-release for beta, RC, and alpha versions.

### Release Validation (`release-validation.yml`)

**Jobs**:
1. **validate**: Downloads and tests release binaries on all platforms
2. **docker-validate**: Tests Docker image functionality

**Features**:
- Automated binary testing
- Docker image validation
- Results posted as release comments

### Changelog (`changelog.yml`)

**Jobs**:
1. **changelog**: Updates CHANGELOG.md using git-cliff

**Features**:
- Automatic changelog generation from commits
- Conventional commit parsing
- Automatic commit and push

## Badge Status

Add these badges to your README.md:

```markdown
[![Build](https://github.com/muratmirgun/socketeer/actions/workflows/build.yml/badge.svg)](https://github.com/muratmirgun/socketeer/actions/workflows/build.yml)
[![Tests](https://github.com/muratmirgun/socketeer/actions/workflows/test.yml/badge.svg)](https://github.com/muratmirgun/socketeer/actions/workflows/test.yml)
[![Coverage](https://codecov.io/gh/muratmirgun/socketeer/branch/main/graph/badge.svg)](https://codecov.io/gh/muratmirgun/socketeer)
[![Go Report Card](https://goreportcard.com/badge/github.com/muratmirgun/socketeer)](https://goreportcard.com/report/github.com/muratmirgun/socketeer)
[![Release](https://img.shields.io/github/v/release/muratmirgun/socketeer)](https://github.com/muratmirgun/socketeer/releases/latest)
[![License](https://img.shields.io/github/license/muratmirgun/socketeer)](LICENSE)
```

## Local Testing

Use the Makefile for local testing:

```bash
# Run all CI checks
make ci

# Run tests with coverage
make test-coverage

# Generate HTML coverage report
make coverage-html

# Run linter
make lint

# Build binary
make build
```

## Secrets Configuration

Required secrets in GitHub repository settings:

### Optional (for enhanced features)
- `CODECOV_TOKEN`: For Codecov integration
- `GORELEASER_KEY`: For GoReleaser Pro features
- `HOMEBREW_TAP_GITHUB_TOKEN`: For Homebrew tap publishing

### Automatic
- `GITHUB_TOKEN`: Automatically provided by GitHub Actions

## Troubleshooting

### Workflow Failures

1. **Lint failures**: Run `make lint` locally to see issues
2. **Test failures**: Run `make test` locally to reproduce
3. **Build failures**: Check Go version compatibility
4. **Coverage failures**: Ensure tests maintain >75% coverage

### Release Issues

1. **Tag format**: Must match `v*` pattern (e.g., v1.0.0)
2. **Pre-release tags**: Use `-beta.`, `-rc.`, or `-alpha.` suffix
3. **GoReleaser errors**: Check `.goreleaser.yml` configuration
4. **Docker push errors**: Verify GHCR permissions

## Best Practices

1. **Always test locally before pushing**
   ```bash
   make ci
   ```

2. **Use conventional commits**
   - `feat:` for features
   - `fix:` for bug fixes
   - `docs:` for documentation
   - `test:` for tests
   - `chore:` for maintenance

3. **Check coverage before merging**
   - Review Codecov comments on PRs
   - Ensure coverage doesn't decrease

4. **Test releases thoroughly**
   - Use pre-releases for testing
   - Validate on all platforms
   - Check Docker images

## Resources

- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [GoReleaser Documentation](https://goreleaser.com/)
- [Codecov Documentation](https://docs.codecov.com/)
- [golangci-lint Documentation](https://golangci-lint.run/)
