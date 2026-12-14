# Server Agent Guide

Go backend for the add-on. See the repo-root `CLAUDE.md` for the overview.

## Unit test conventions

Run tests with `make -C update-manager test-server` (`go test -race`). Related targets:
`lint-server` (`go vet` + `goimports -w`) and `generate-mocks`.

1. **Assertions: testify.** Use `assert` for checks that let the test keep going and
   `require` for checks the rest of the test depends on (errors, nil checks, lengths
   before indexing). Don't use bare `if got != want { t.Errorf(...) }`.

2. **Mocks: mockery.** Mock interfaces with [mockery](https://vektra.github.io/mockery/latest/)
   rather than hand-written fakes. `make generate-mocks` mocks every exported interface in
   the module (see `.mockery.yml`) into a `mocks` package next to the source, one file per
   source package (e.g. `homeassistant/mocks/homeassistant.go`). Commit the output and never
   edit it by hand; CI regenerates it and fails on drift. Set expectations through
   `EXPECT()` and create mocks with `NewMockX(t)`, which verifies expectations on cleanup.
   New interfaces must be exported to be mocked.

3. **Harness pattern.** Give each entity under test a harness that embeds it and exposes
   its mocked dependencies as `Mock*` fields, built by a `newXHarness(t)` constructor so
   every test gets fresh state (see `api/updateables/list_test.go`).

4. **One `Test*` per function, many `t.Run` subtests.** Create the harness inside each
   subtest. For cases differing only in inputs, use a `map[string]struct{...}` table keyed
   by test name, not a slice with a `name` field.

5. **Suites only for shared setup.** Reach for `testify/suite` when several tests share
   helpers or a harness; otherwise plain subtests.

Test files sit beside the code as `<source>_test.go` in the same package.
