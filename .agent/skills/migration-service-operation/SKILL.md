---
name: migration-service-operation
description: Implement or review a ThunderID migration operation that requires business-service dependency injection. Use when a release migration needs application, entity, organization, or another ThunderID service rather than SQL access alone.
---

# Migration Service Operation

This skill is self contained. It covers only the **service dependency seam**: how a migration
operation receives information or behaviour from a ThunderID service. Everything else about operations
lives in the migration skills:

- plan the change with `migration-plan` first (phase, kind, mode, rollback);
- implement the operation with `migration-operation`;
- test it with `migration-testing`;
- review it with `migration-review`. The hub is `migration-system`.

## Decision

The migration engine does not know about ThunderID business services. It runs operations through the
existing `engine.Operation`, `engine.AtomicOperation` and `engine.ResumableOperation` contracts.

Service injection happens while a release builds its plan. An operation declares the smallest
interface it needs, receives it through its constructor, and is returned to the engine as an ordinary
operation. The `operations` package keeps one `Dependencies` struct shared by every release, and the forwarding path runs
through `current` and `cmd/server`.

The boundary is enforced by `internal/system/migration/boundary_test.go`: the engine, operations, releases and
`current` import only database and utility infrastructure, never a business package, `declarative_resource` or the
`declarative` package, and no server package imports migration.

Do not add speculative dependency fields, a global service registry or a separate "programmatic
operation" executor before a real migration requires them.

Most of what an operation needs beyond SQL is information the database does not hold, such as the
declarative resource files. Read those files directly with the resource loader and parse only the
fields the operation needs. Every provider in release 2.0.0 works this way. Write data with SQL
through the operation's own execution access. Reserve a live ThunderID service for a need that no
file read and no SQL can meet, and then follow the obligations below. A service is written for the
final schema and changes over time, while a migration must behave the same on every run.

## The seam

```text
cmd/server composition
        | calls the declarative package, or builds a service when required (lazily)
        v
current release selector           (alias of operations.Dependencies, forwards them)
        | forwards the dependencies to the selected release
        v
release plan construction          (migrationPlan in release.go)
        | injects narrow interfaces into operation constructors
        v
migration operation                (an ordinary engine operation)
        | implements an existing engine contract
        v
migration engine                   (never imports business packages)
```

| Layer | Owns |
|---|---|
| Operation file in `operations/` | The narrow interface, the logic using it |
| `operations/dependencies.go` | The `Dependencies` struct |
| `release.go` | Constructing sources, operation order and phase membership |
| `current/current.go` | Release selection. Forwards types with aliases. No initialisation, no logic |
| `migration/declarative/` | The readers of declarative resource files. The only migration package that knows the server's resource formats and loader |
| `cmd/server/migration_cmd.go` | Calls the declarative constructors and any other concrete provider construction, and fills `Dependencies` |
| Engine | Dispatching atomic, online or resumable operations. Nothing service specific |

## Adding a service backed operation

### 1. Define a narrow interface next to the operation

Declare only the methods the migration uses. Do not depend on a large service interface because the
concrete implementation happens to provide it. The interface belongs in the `operations` package, in the
operation file when only that operation uses it.

```go
// DeclarativeEntityTypes lists the entity types defined in declarative resource files.
type DeclarativeEntityTypes interface {
	ListDeclarativeEntityTypes(ctx context.Context) ([]DeclarativeEntityType, error)
}
```

Export the small data types the interface returns (here `DeclarativeEntityType`) so `current` and
`cmd/server` can alias and fill them.

### 2. Wrap it in a lazy source

A provider is a function, so phases and commands that do not need it never build the service graph
behind it. A small source type resolves it on first use and caches the result for the process.

```go
type declarativeEntityTypeSource struct {
	provider func() (DeclarativeEntityTypes, error)
	once     sync.Once
	types    []DeclarativeEntityType
	err      error
}

func (s *declarativeEntityTypeSource) list(ctx context.Context) ([]DeclarativeEntityType, error) {
	if s == nil || s.provider == nil {
		return nil, nil // no declarative data
	}
	s.once.Do(func() {
		lister, err := s.provider()
		if err != nil {
			s.err = err
			return
		}
		s.types, s.err = lister.ListDeclarativeEntityTypes(ctx)
	})
	return s.types, s.err
}
```

The CLI is a one shot process, so process wide caching is fine. Do not rely on it to observe later
changes.

### 3. Declare the release dependency

Add a narrowly typed, lazy field to the existing `operations.Dependencies` struct, only when an
operation consumes it. Document what it provides and what happens when it is nil.

```go
type Dependencies struct {
	// DeclarativeEntityTypes lazily provides the read-only entity types defined in declarative resource
	// files, which have no ENTITY_TYPES row. When nil, the operations map entity types from the
	// database alone.
	DeclarativeEntityTypes func() (DeclarativeEntityTypes, error)
}
```

Build the source once in `migrationPlan` and pass it to every operation that needs it, forward and
rollback alike, so both directions see the same data:

```go
declaredEntityTypes := operations.NewDeclarativeEntityTypeSource(dependencies.DeclarativeEntityTypes)
backfill := operations.NewBackfillEntityTypeHandleOperation(declaredEntityTypes)
```

### 4. Forward through `current`

Use type aliases when no adaptation is needed. `current` never initialises services.

```go
type Dependencies = operations.Dependencies
type DeclarativeEntityTypes = operations.DeclarativeEntityTypes
```

### 5. Construct the service in `cmd/server`

The composition layer owns configuration dependent initialisation. It builds only what the release
needs, lazily. For declarative resource files that is a reader of the files and no service at all. For
anything else it builds the service graph the release needs and adapts the real service to the narrow
interface.

```go
releaseDefinition, err := current.DefinitionWithDependencies(current.Dependencies{
	DeclarativeEntityTypes:       declarative.NewEntityTypesProvider(),
	DeclarativeConnections:       declarative.NewConnectionsProvider(),
	DeclarativeOrganizationUnits: declarative.NewOrganizationUnitsProvider(),
})
```

Do not make the engine import application packages. Do not start HTTP routes, MCP tools, background
jobs or the full serving lifecycle to obtain a service. Close any resources the migration owns when the
command ends.

## Worked examples in release 2.0.0

### Declarative entity types

Entity types defined in declarative resource files have no `ENTITY_TYPES` row. Operations that map
stored names to handles, and the handle backfill, must still know them.

- `migration/declarative/entity_types.go`: `NewEntityTypesProvider()` reads the
  entity type documents with the declarative resource loader, in the same order of precedence as the
  server (a file given with `--resources`, then the multi-document files in the resources root, then
  the `user_types` directory), and keeps the category, handle, display name and whether the schema
  declares `sub` or a string `name`. It builds no service, so it needs no organization unit, no
  authorization, no cache and no database.
- Only the declarative half is injected. Database entity types are still read by the operations' own SQL.
- Declarative types are not bound to a deployment (the file store has no such concept), so they apply to
  every deployment being migrated. Merge them by category and value, not by deployment.
- Rules in the mapping: database mapping first; a value that is already a handle is accepted unchanged
  so re-runs are safe; a name defined differently in the database and in the files is an **error naming
  both handles**. The migration never guesses.
- The handle backfill reserves declarative handles when generating new ones, and its verifier reports a
  database row that clashes with one as `invalid`, because the server refuses to start when a database
  entity type shares a handle with a declarative one in the same category.

Pitfalls found while building it:

- A document without a `category` is a user type, as in the server. The schema is an inline object or a
  JSON string. A category other than `user` or `agent` is an error that names the handle.
- The reader does not run the server's validation (handle format, unique handles, one agent type per
  organization unit, organization unit resolution). A migration reads what the files say and does not
  reject a resource set the server would refuse at startup.
- The result is ordered users first, then agents, each by handle, so it does not depend on file order.
- If the server changes the entity type document format, update the parser here. The tests in
  `migration/declarative/entity_types_test.go` cover each field the migration reads.
- A nil provider is treated as "no declarative types" so tools and tests that omit it keep working.
  `cmd/server` always supplies it. See "Missing provider behaviour" below.

### Declarative organization units

`migration/declarative/organization_units.go` reads the organization unit documents and keeps only the id and
handle. `Dependencies.SystemOrganizationUnitID` (from `server.system_ou_id`) is a plain string, not a provider, and is carried
inside `operations.NewDeclarativeOrganizationUnitSource(provider, systemID)`. The organization unit owner operations
(`82_90_`) use both to find the owner of rows that had none.

### Declarative connections

`migration/declarative/connections.go` reads every connection document the declarative
loader would read, in the same order of precedence, with the resource loader, and keeps only the
identifier and vendor type of each. Operations use it to find which connection issued a legacy value.
The provider holds no services at all, which keeps it cheap and read only.

## Required design

- Keep the migration engine independent of ThunderID business packages.
- Implement the operation through the existing atomic or resumable contract (online is for SQL only
  schema changes). Do not introduce a separate programmatic operation executor.
- Define the smallest service interface needed in the `operations` package, preferably next to the operation.
- Inject it through the operation constructor.
- Add narrowly typed fields to the existing release dependency seam only when a concrete operation
  consumes them. No universal registries, no speculative providers.
- Let the release construct operations, `current` select and forward, and `cmd/server` initialise
  concrete services.
- Prefer lazy providers so migrations that do not need a service avoid initialising it.

## Preserve the migration guarantees

A service backed operation keeps every guarantee of a SQL operation:

- **Context and deployment.** The service uses the migration execution context and the resolved
  deployment identity when applicable.
- **Transaction.** Database writes and the operation's progress participate in the migration
  transaction when atomic completion is required. Prefer **read only providers** and write with the
  operation's own execution access. Then the engine's write fence, verifiers and transaction boundary
  all apply. A service that writes bypasses the fence and must be proven to join the transaction.
- **Checkpoint.** A resumable operation persists enough in its checkpoint to restart safely.
- **Side effects.** The developer assesses external side effects, caches, idempotency and retry
  behaviour. A repeated call must be harmless.
- **Phase placement** stays in the release plan. Using a service does not decide expand, migrate or
  contract.
- **Compatibility** with concurrently serving binaries is assessed like any other operation.

### Missing provider behaviour

Choose deliberately. Release 2.0.0 treats a nil entity type provider as "no declarative data" so existing callers
keep working. The counterexample is the organization unit owner operations: an undeclared or empty system organization
unit makes their readiness `blocked`, because guessing an owner would be wrong. If a missing provider could cause wrong conversions, return a clear error from the
constructor or the plan builder instead. Return an error when the selected phase contains an operation
whose required provider is absent.

## Implementation checks

1. Identify whether the operation is atomic or resumable from its transaction and checkpoint needs, not
   from whether it uses SQL or a service.
2. Verify the injected service uses the migration context and resolved deployment identity where
   applicable.
3. Verify database writes and migration progress have the required transaction boundary.
4. Review idempotency, retries, caches, external side effects, and compatibility with concurrently
   serving binaries.
5. Keep phase assignment in the release plan.
6. Add focused operation tests and release construction tests.
7. Add PostgreSQL integration coverage when real service initialisation, transaction participation, or
   persistence behaviour must be proven.

Do not copy an existing provider mechanically. Inspect the real service's initialisation graph and
transaction behaviour, then wire only what the concrete operation requires.

## Testing requirements

Test in layers proportional to the operation:

1. **Operation with a narrow fake.** Verify service calls, transformation behaviour and error
   propagation, including a conflict between database and declarative data.
2. **Release construction.** With the required dependency, with it nil, and with a failing provider.
3. **Standalone command with the real service graph** when initialisation or transaction participation
   is material. The tests in `migration/declarative` show the pattern for the file readers.
4. **PostgreSQL integration** for any operation whose service writes: prove rollback on failure and
   completed migration progress on success. For read only providers, assert the migrated data in the
   Docker suite using the declarative resource files in `backend/tests/migration/resources`.

An integration test that only shows a service method can be called is not enough. Assert the migrated
data and the durable migration state.

## What remains generic

- The engine dispatches atomic, online or resumable operations without knowing how they are
  implemented.
- SQL and service access may be used by any execution style.
- The release owns operation order and phase membership.
- `current` owns release selection.
- `cmd/server` fills `Dependencies`. The `declarative` package owns reading the resource files.

Only release specific operation code should know which ThunderID services it needs.
