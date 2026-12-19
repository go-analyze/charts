# Contributing

Thank you for your interest in helping contribute to go-analyze/charts!

## Getting Started

**Setup:**
```bash
# Fork the repository, then clone your fork
git clone https://github.com/YOUR_USERNAME/charts
cd charts

# Install dependencies
go mod download

# Verify your setup
make test
```

## Development Workflow

**Available Commands:**
```bash
make test          # Run tests with race detection and coverage
make test-update   # Regenerate all SVG golden files in testdata/svg
make test-cover    # Generate HTML coverage report
make bench         # Run benchmarks
make lint          # Run linting and static analysis
```

**Before submitting changes:**
1. Ensure all tests pass: `make test`
2. Ensure linting passes: `make lint`
3. Add tests for new features or bug fixes

## Pull Requests

1. Create a feature branch on your personal fork
2. Make your changes following existing code patterns
3. Run `make test && make lint` to verify everything passes
4. Commit with clear, descriptive messages
5. Push to your fork and open a pull request
6. Describe your changes and link any related issues

## Project Standards

### Comments

Comments should be clear and concise. Describe non-obvious context, not what the code obviously does.

### Visual Changes

Any change that alters rendered output needs a matching visual test update:

- Update existing SVG golden files when rendering changes intentionally
- Add new golden test cases when the change is not already covered

Include new or regenerated golden files (generated with `make test-update`) in the PR so the visual change can be reviewed from the test diff alone.

## Testing Guidelines

- Assertions rely on `testify` (`require` for setup, `assert` for assertions)
- Avoid assertion messages unless the message provides context outside of the test point or the variables being evaluated

## Need Help?

If you have questions or need guidance, please [open an issue](https://github.com/go-analyze/charts/issues/new?template=question.md) and we'll be happy to help!
