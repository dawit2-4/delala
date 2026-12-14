package services

// Test helpers and mocks live in test_utils_test.go so they are not compiled
// into the production binary. This file is kept intentionally: the
// snapshot-based push used for this repo cannot delete remote files, so
// removing it would leave a stale copy on GitHub duplicating the helpers.
