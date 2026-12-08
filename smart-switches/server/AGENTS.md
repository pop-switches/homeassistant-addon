# Server Agent Guide

Go backend for the add-on. See the repo-root `CLAUDE.md` for architecture and `make` targets.

## Unit test conventions

Run tests with `make test-server` (`go vet` + `go test -race`).

1. **Assertions: testify.** Use `github.com/stretchr/testify/assert` for checks that
   should let the test keep going, and `require` for checks the rest of the test
   depends on (errors, nil checks, lengths before indexing). Don't use bare
   `if got != want { t.Errorf(...) }`.

2. **Mocks: mockery.** Mock interfaces with
   [mockery](https://vektra.github.io/mockery/latest/) rather than hand-written fakes.
   Configure it in `.mockery.yml`, generate the mocks, and commit them. Don't edit
   generated files by hand. Set expectations through the generated `EXPECT()` API
   and assert them with the mock's constructor (`NewMockX(t)`), which verifies
   expectations on cleanup.

3. **Harness pattern.** Give each entity under test a harness: a struct that embeds
   the entity and adds `Mock*` fields exposing its mocked dependencies.

   ```go
   type handlerHarness struct {
       *Handler
       MockStore *store.MockStore
       MockHA    *homeassistant.MockClient
   }

   func newHandlerHarness(t *testing.T) *handlerHarness {
       h := &handlerHarness{
           MockStore: store.NewMockStore(t),
           MockHA:    homeassistant.NewMockClient(t),
       }
       h.Handler = NewHandler(h.MockStore, h.MockHA)
       return h
   }
   ```

   Tests call the entity's methods directly on the harness and set expectations on
   its `Mock*` fields. Build harnesses in a `newXHarness(t)` constructor so each test
   gets fresh state.

4. **One `Test*` function, many `t.Run` subtests.** Prefer a single `TestThing` per
   function or method under test, with a `t.Run("case name", ...)` for each case,
   over many separate top-level `Test*` functions. Create the harness inside each
   subtest so cases don't share state. Use a table of cases when they differ only
   in inputs and expected outputs.

   Write table-driven tests as a `map[string]struct{...}` keyed by test name, not a
   slice of structs with a `name` field. Keys must be unique, so duplicate names
   can't slip in, and the name reads first on each case.

   ```go
   tests := map[string]struct {
       input string
       want  string
   }{
       "bare string": {input: `"script.on"`, want: "script.on"},
       "object":      {input: `{"cmd":"script.on"}`, want: "script.on"},
   }
   for name, tc := range tests {
       t.Run(name, func(t *testing.T) {
           // ...
       })
   }
   ```

5. **Suites for shared helpers.** When several tests share setup, helpers or a
   harness, use `testify/suite` and put the helpers on the suite. Don't reach for a
   suite for a handful of independent cases; plain `t.Run` subtests are enough.
