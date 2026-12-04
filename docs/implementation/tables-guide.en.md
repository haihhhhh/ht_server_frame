# Loading tables and reading versioned snapshots

[简体中文](tables-guide.md) · **English**

`tables` is an optional module built entirely on the Go standard library. It loads exported table data at service startup without running Excel or Luban. The project supplies `Decode`, `Validate` and `Clone`, and determines the business schema, JSON or binary format, and generated types.

## Inputs and limits

`tables.New[T](source fs.FS, manifest tables.Manifest, opts tables.Options[T])` creates a loader that implements `host.Module`.

- The manifest identifies the data version, schema version, export tool and code compatibility version, as well as file names and SHA-256 checksums. Supply it with the build or release artifacts. Checksums detect corrupted or mixed files. They cannot authenticate an untrusted publisher and do not act as a signature.
- `SchemaVersion` and `CodeVersion` must exactly match the values specified by the project. `CodeVersion` identifies reader compatibility. It need not change on every Git commit, and the loader does not interpret semantic version ranges.
- `RequiredFiles` lists files that must appear in the manifest. Every file in the manifest must exist and pass checksum verification. Other files in the source directory are not passed to `Decode`.
- `MaxFiles`, `MaxFileBytes` and `MaxTotalBytes` must all be positive. The loader checks file sizes first and also limits the actual reads, so growth during a read cannot bypass the limit. The limits apply to input bytes. Decoded objects may occupy more heap memory. `Decode`, `Validate` and `Clone` are trusted project code and must bound any expansion.
- File names must be valid `fs` paths. Traversal components such as `..` are disallowed. Use a trusted `fs.FS`. Path checks do not isolate symbolic links or provide an operating-system sandbox.

`New` copies the manifest and required-file slices. Later changes to the caller's slices do not affect the module. Keep runtime configuration such as ports and secrets separate from table bundles. This module neither reads environment variables nor writes logs. Project callbacks can include diagnostic context in their errors. Callers must avoid exposing raw internal errors to clients.

## Three project functions

```go
// T can be a generated table type or a hand-written aggregate.
Decode(ctx context.Context, files map[string][]byte) (T, error)
Validate(ctx context.Context, candidate T) error
Clone(candidate T) T
```

`Decode` receives verified files from the current manifest. `Validate` checks row constraints and references across tables. After both succeed, `Clone` supplies the value to publish. Copy maps, slices or pointers that callers could mutate. If an entire published version is immutable and its query methods expose no writable internal data, `Clone` can return a shared read-only view of that version.

The module allows a single initialization. A failed initialization does not retry automatically or expose partially loaded tables. A new startup must create a fresh module to retry. The context is checked between stages and before each file read. It cannot interrupt a callback that ignores cancellation or a blocking `fs.Read`.

## Host integration and reads

Register the module as `host.Entry{Name: "tables", Module: tableModule}`. Other modules that use the tables declare `DependsOn: []string{"tables"}`. If the bundle fails to load, `Host.Start` fails and admission remains closed. No partially initialized data reaches business code.

Take one snapshot per business operation.

```go
snapshot, err := tableModule.Snapshot()
if err != nil { return err }
version := snapshot.Version()
data := snapshot.Value()
// Use data and version throughout this operation. Do not read individual tables again.
```

At request start, `Snapshot` uses one atomic read to obtain the current version. `Value` then calls the project's `Clone`. In the template the inventory and profile components share the request's read-only configuration in the same player loop. If a reload happens during the operation, consuming an item and adding its experience still use the same version.

`Close` drops the module's snapshot reference. Subsequent `Snapshot` calls return `ErrNotReady`. Operations already holding snapshots keep their versions, and Go reclaims memory once references are gone. A concurrent `Close` prevents publication after an initialization callback returns but cannot terminate the callback. Normally the host calls initialization and shutdown in order. If called concurrently, the return of `Close` does not signal that `Init` has finished.

## Reload scope

Call `Reload(ctx, source, manifest)` with a separate directory containing the new bundle and its manifest. It reloads only the current process. The original snapshot remains readable during preparation. A concurrent reload receives `ErrReloading`. All files switch together after successful validation. Failure at any step leaves the old version active.

The template's game console accepts `reload-tables <complete-bundle-directory>`. See the [template's table assembly](https://github.com/haihhhhh/ht_server_game_template/blob/master/common/gamedata/load.go) for decoding, validation and read-only Clone configuration. The [level table extension](https://github.com/haihhhhh/ht_server_game_template/blob/master/common/gamedata/level.go) builds an index to look up a level by cumulative experience. Run the reload command independently on each game process.
