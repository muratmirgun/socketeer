#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if version is provided
if [ -z "$1" ]; then
    print_error "Version number is required"
    echo "Usage: $0 <version>"
    echo "Example: $0 v1.0.0"
    exit 1
fi

VERSION=$1

# Validate version format
if [[ ! $VERSION =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[a-zA-Z0-9]+)?$ ]]; then
    print_error "Invalid version format. Expected format: v1.0.0 or v1.0.0-beta.1"
    exit 1
fi

print_info "Preparing release $VERSION"

# Check if we're on main branch
CURRENT_BRANCH=$(git branch --show-current)
if [ "$CURRENT_BRANCH" != "main" ]; then
    print_warn "You are not on the main branch (current: $CURRENT_BRANCH)"
    read -p "Do you want to continue? (y/N) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 1
    fi
fi

# Check for uncommitted changes
if [[ -n $(git status -s) ]]; then
    print_error "You have uncommitted changes. Please commit or stash them first."
    git status -s
    exit 1
fi

# Pull latest changes
print_info "Pulling latest changes..."
git pull origin main

# Run tests
print_info "Running tests..."
if ! make test; then
    print_error "Tests failed. Please fix them before releasing."
    exit 1
fi

# Run linter
print_info "Running linter..."
if ! make lint; then
    print_error "Linting failed. Please fix the issues before releasing."
    exit 1
fi

# Update version in version.go if it exists
if [ -f "internal/version/version.go" ]; then
    print_info "Updating version in version.go..."
    sed -i.bak "s/Version = \".*\"/Version = \"$VERSION\"/" internal/version/version.go
    rm internal/version/version.go.bak
    git add internal/version/version.go
fi

# Generate changelog
print_info "Generating changelog..."
if command -v git-cliff &> /dev/null; then
    git-cliff --tag $VERSION -o CHANGELOG.md
    git add CHANGELOG.md
else
    print_warn "git-cliff not found. Skipping changelog generation."
fi

# Commit version bump
if [[ -n $(git status -s) ]]; then
    print_info "Committing version bump..."
    git commit -m "chore(release): prepare for $VERSION"
fi

# Create and push tag
print_info "Creating tag $VERSION..."
git tag -a $VERSION -m "Release $VERSION"

print_info "Pushing changes and tag..."
git push origin main
git push origin $VERSION

print_info "✅ Release $VERSION has been created!"
print_info "GitHub Actions will now build and publish the release."
print_info "Check the progress at: https://github.com/muratmirgun/socketeer/actions"
