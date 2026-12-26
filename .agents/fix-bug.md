# Fix a bug

1. Reproduce the report with a test, on the mock Proxmox API in `internal/pvefake`. When the mock answers differently
   from the real API, correct the mock first.
2. See the test fail the same way as the report, before any fix.
3. Find the first wrong decision in the code, and fix it there. Do not add a special case where the fault only shows.
4. When a failed request caused it, check that the request is in the tests that fail each request once:
   `internal/provider/failures_test.go` and `internal/setup/failures_test.go`.
5. Run `golangci-lint run` and `scripts/test.sh`.
6. Open the pull request with scope `revision`, and a change log item that starts with `Fixed:`.
