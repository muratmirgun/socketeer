# CI/CD Documentation

This document describes the CI/CD pipeline for Socketeer.

## Overview

Socketeer uses GitHub Actions for continuous integration and deployment. The pipeline includes:

- **Linting**: Code quality checks with golangci-lint
- **Testing**: Unit tests, integration tests, and CLI tests
- **Coverage**: Code coverage reporting with Codecov and Coveralls
- **Building**: Multi-platform binary builds
- **Releasing**: Automated releases with GoReleaser
- **Docker**: Container image publishing to GitHub Container Registry

## Workflows

### 1. Build and Test (`build.yml`)

**Triggers**: Push to `main`/`develop`, Pull requests

**Jobs**:
- `lint`: Runs golangci-lint and checks formatting
- `test`: Runs unit tests on multiple Go versions
- `integration-test`: Runs integration tests
- `build`: Builds binaries for Linux, macOS, and Windows
- `snapshot`: Creates snapshot releases (main branch only)

### 2. Lint (`lint.yml`)

**Triggers**: Push to `main`/`develop`, Pull requests

**Jobs**:
- `golangci`: Runs golangci-lint with custom configuration
- `format`: Checks gofmt and goimports
- `vet`: Runs go vet

### 3. Tests (`test.yml`)

**Triggers**: Push to `main`/`develop`, Pull requests

**Jobs**:
- `unit-tests`: Runs unit tests with coverage on multiple Go versions
- `integration-tests`: Runs integration tests
- `cli-tests`: Tests CLI commands on multiple platforms
- `test-summary`: Aggregates test results

### 4. Coverage (`coverage.yml`)

**Triggers**: Push to `main`/`develop`, Pull requests

**Jobs**:
- `coverage`: Generates coverage reports and uploads to Codecov/Coveralls
- `package-coverage`: Analyzes per-package coverage

**Coverage Thresholds**:
- Project: 75% minimum
- Patch: 70% minimum

### 5. Release (`release.yml`)

**Triggers**: Push tags matching `v*`

**Jobs**:
- `test`: Pre-release tests
- `release`: Creates GitHub release with GoReleaser
- `docker`: Builds and pushes Docker images
- `announce`: Posts release announcement

### 6. Pre-release (`pre-release.yml`)

**Triggers**: Push tags matching `v*-beta.*`, `v*-rc.*`, `v*-alpha.*`

**Jobs**:
- `test`: Pre-release tests
- `pre-release`: Creates pre-release with GoReleaser

### 7. Release Validation (`release-validation.yml`)

**Triggers**: Release published

**Jobs**:
- `validate`: Downloads and tests release binaries on all platforms
- `docker-validate`: Tests Docker image

### 8. Changelog (`changelog.yml`)

**Triggers**: Push to `main`, Manual trigger

**Jobs**:
- `changelog`: Updates CHANGELOG.md using git-cliff

## Secrets Required

The following secrets need to be configured in GitHub repository settings:

### Required
- `GITHUB_TOKEN`: Automatically provided by GitHub Actions

### Optional
- `CODECOV_TOKEN`: For Codecov integration
- `GORELEASER_KEY`: For GoReleaser Pro features
- `HOMEBREW_TAP_GITHUB_TOKEN`: For Homebrew tap publishing

## Local Development

### Running Tests Locally

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Generate HTML coverage report
make coverage-html

# Run linter
make lint

# Run all CI checks
make ci
```

### Creating a Release

#### Automated (Recommended)

```bash
# Use the release script
./scripts/release.sh v1.0.0
```

#### Manual

```bash
# Create and push tag
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

## Release Process

1. **Prepare Release**
   - Update version in code if needed
   - Update CHANGELOG.md
   - Commit changes

2. **Create Tag**
   - Use semantic versioning (v1.0.0)
   - For pre-releases: v1.0.0-beta.1, v1.0.0-rc.1

3. **Push Tag**
   - GitHub Actions automatically triggers release workflow
   - GoReleaser builds binaries for all platforms
   - Docker images are built and pushed
   - GitHub release is created with changelog

4. **Validation**
   - Release validation workflow tests binaries
   - Docker validation tests container images
   - Results are posted as comments on release

5. **Announcement**
   - Release is announced automatically
   - Update documentation if needed
   - Notify users through appropriate channels

## Troubleshooting

### Build Failures

1. Check the workflow logs in GitHub Actions
2. Run tests locally: `make test`
3. Run linter locally: `make lint`
4. Ensure all dependencies are up to date: `go mod tidy`

### Release Failures

1. Verify tag format matches `v*` pattern
2. Check GoReleaser configuration: `.goreleaser.yml`
3. Ensure all tests pass before tagging
4. Verify required secrets are configured

### Coverage Issues

1. Run coverage locally: `make coverage`
2. Check coverage thresholds in `codecov.yml`
3. Add tests for uncovered code
4. Update coverage configuration if needed

## Best Practices

1. **Always run tests locally before pushing**
   ```bash
   make ci
   ```

2. **Use conventional commits for better changelogs**
   - `feat:` for new features
   - `fix:` for bug fixes
   - `docs:` for documentation
   - `test:` for tests
   - `chore:` for maintenance

3. **Create pre-releases for testing**
   ```bash
   git tag -a v1.0.0-beta.1 -m "Beta release"
   git push origin v1.0.0-beta.1
   ```

4. **Review coverage reports before merging**
   - Check Codecov comments on PRs
   - Ensure coverage doesn't decrease

5. **Test releases on all platforms**
   - Download release binaries
   - Test on Linux, macOS, and Windows
   - Verify Docker images work correctly

## Monitoring

### GitHub Actions Dashboard
- View workflow runs: https://github.com/muratmirgun/socketeer/actions
- Check workflow status badges in README

### Coverage Reports
- Codecov: https://codecov.io/gh/muratmirgun/socketeer
- Coveralls: https://coveralls.io/github/muratmirgun/socketeer

### Release Status
- Latest release: https://github.com/muratmirgun/socketeer/releases/latest
- All releases: https://github.com/muratmirgun/socketeer/releases

## Contributing

When contributing to Socketeer:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests and linter locally
5. Push to your fork
6. Create a pull request
7. Wait for CI checks to pass
8. Address any review comments

All pull requests must:
- Pass all CI checks
- Maintain or improve code coverage
- Follow code style guidelines
- Include appropriate tests
