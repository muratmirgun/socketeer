# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Comprehensive CI/CD pipeline with GitHub Actions
- Automated testing workflows for unit, integration, and CLI tests
- Code coverage reporting with Codecov and Coveralls integration
- Automated release process with GoReleaser
- Changelog generation with git-cliff
- Docker image publishing to GitHub Container Registry
- Homebrew tap support for easy installation
- Makefile for local development and testing

### Changed
- Enhanced GoReleaser configuration with multi-platform support
- Improved linting configuration with golangci-lint
- Updated GitHub Actions workflows to use latest versions

### Fixed
- Fixed .golangci.yml syntax (converted from JSON to YAML)

## [0.1.0] - Initial Release

### Added
- Initial project structure
- Basic CLI commands (init, generate, validate, serve, fmt, config, version)
- REST API annotation support
- WebSocket API annotation support
- OpenAPI 3.0 specification generation
- WebSocket specification generation
- Interactive documentation server
- REST API playground
- WebSocket playground
- Theme support (light/dark mode)
- Configuration system with YAML, environment variables, and CLI flags
- Comprehensive test coverage
- Example projects

[Unreleased]: https://github.com/muratmirgun/socketeer/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/muratmirgun/socketeer/releases/tag/v0.1.0
