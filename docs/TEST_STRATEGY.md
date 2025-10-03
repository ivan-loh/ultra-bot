# Ultra Telegram Bot - Test Strategy

## Overview
This document outlines the comprehensive testing strategy for the Ultra Telegram Bot to ensure reliability, maintainability, and correctness.

## Test Pyramid

```
         /\
        /E2E\        <- End-to-End Tests (10%)
       /------\
      /  INT   \     <- Integration Tests (20%)
     /----------\
    /    UNIT    \   <- Unit Tests (70%)
   /--------------\
```

## Test Categories

### 1. Unit Tests (70% of tests)
Test individual functions and methods in isolation.

**Coverage Areas:**
- Config loading and validation
- Message selection logic
- Stats tracking
- Retry logic
- Image caching
- Command parsing

**Key Test Cases:**
- Config with valid/invalid environment variables
- Message randomization distribution
- Easter egg probability calculations
- Retry backoff timing
- Error handling paths

### 2. Integration Tests (20% of tests)
Test component interactions without external dependencies.

**Coverage Areas:**
- Bot initialization with config
- Handler registration and routing
- Message flow through handlers
- Stats aggregation
- Logging integration

**Key Test Cases:**
- Bot creation with various configs
- Command routing to correct handlers
- Image loading and caching flow
- Stats updates during operations

### 3. End-to-End Tests (10% of tests)
Test complete user scenarios with mocked Telegram API.

**Coverage Areas:**
- Full command execution paths
- Easter egg triggering
- Error recovery scenarios
- Performance under load

**Key Test Cases:**
- `/ultra` command with all response types
- `/gundam` and `/zaku` with image/text variations
- Network failure and retry scenarios
- Concurrent command handling

## Test Utilities

### Mocks
- `MockBotAPI`: Simulates Telegram Bot API
- `MockFileSystem`: Controls image loading behavior
- `MockRandom`: Deterministic random for testing probabilities

### Helpers
- `TestConfig`: Creates test configurations
- `CaptureLog`: Captures log output for assertions
- `AssertMessage`: Validates message structure

## Test Data

### Test Images
- Valid test images (1x1 pixel JPGs)
- Invalid/corrupted image files
- Missing image scenarios

### Test Configurations
- Default config
- Custom probabilities
- Missing environment variables
- Invalid values

## Performance Testing

### Benchmarks
- Message selection performance
- Image loading speed
- Concurrent command handling
- Memory usage under load

### Load Testing
- 100 concurrent users
- 1000 commands/minute
- Memory leak detection
- Goroutine leak detection

## Coverage Goals

- Overall: **80%+ coverage**
- Critical paths: **95%+ coverage**
- Error handling: **100% coverage**

## Test Execution

### Local Development
```bash
make test           # Run all tests
make test-unit      # Unit tests only
make test-integration # Integration tests
make test-e2e       # End-to-end tests
make test-coverage  # Generate coverage report
make test-race      # Run with race detector
```

### CI/CD Pipeline
1. Run linter
2. Run unit tests
3. Run integration tests
4. Run e2e tests
5. Generate coverage report
6. Check coverage thresholds

## Test Best Practices

1. **Isolation**: Tests should not depend on external services
2. **Determinism**: Tests must produce consistent results
3. **Speed**: Unit tests < 10ms, Integration < 100ms, E2E < 1s
4. **Clarity**: Test names describe what and why
5. **Maintenance**: Update tests with code changes

## Anti-Patterns to Avoid

1. Testing implementation details
2. Overly complex test setups
3. Flaky tests depending on timing
4. Tests that require specific order
5. Hard-coded test data in source files