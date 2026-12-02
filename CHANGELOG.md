# Changelog

All notable changes to `github.com/standards-lab/go-core` are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the module adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.15.0] - 2026-12-02

The `event` package gains the CloudEvents JSON format beside its binary codec, so a service can
write an event as one JSON document, such as an SSE relay's `data:`. The release adds no breaking
change.

### Added

- `event.EncodeJSON` and `event.DecodeJSON` map an `Event` to and from the CloudEvents 1.0 JSON
  format, carrying every attribute and extension the binary codec carries. JSON data is written
  verbatim as `data` and any other data as `data_base64`, so the bytes round-trip unchanged.
  Decoding refuses a document whose specversion is not 1.0, that lacks a required attribute,
  that has an invalid extension name, or that has both `data` and `data_base64`; it returns
  `time` in UTC.

### Changed

- Each package's unit tests sit in its `test/` directory as an external test package
  (`<pkg>/test/*_test.go`), `graph/graphtest` and `process/processtest` included. No exported API
  changes.
- The repository's check runs as step scripts in `scripts/check/` (`go.sh`, `lints.sh`), which
  `mise run check` runs in turn.
- Agent tasks live in the agent area, `.agent/mise-tasks/`, which only the `agent` profile
  (`mise.agent.toml`, under `MISE_ENV=agent`) loads: one task per check step, plus `test`, `vet`,
  and `lint`, which replace the inline tasks of those names. A person's tasks are `check`,
  `currency`, `upgrade`, `fmt`, and `tidy`. The inline `build` task is removed, since the module
  ships no command.
- `currency` and `upgrade` run `scripts/currency.sh`, the script sqlate and go-database share, in
  its `report` and `upgrade` modes; `upgrade` also moves the workflows' action pins and
  skips a pin the `HOLDS` list in `mise.toml` names.

## [v0.14.0] - 2026-11-28

A new `sse` package reads and writes server-sent event streams. It joins go-core because the
pattern is process-level and universal: clients read event streams and servers write them, and the
package serves both, not one alone. The release adds no breaking change.

### Added

- `sse`, which reads and writes a server-sent event stream, the WHATWG `text/event-stream` format,
  on the standard library alone. `NewDecoder` reads any `io.Reader` and returns a `Decoder`, whose
  `Next` returns the stream's next `Event` as soon as the blank line ending it arrives: its `Type`,
  its `Data` as a `[]byte` of its own, and the stream's last event `ID`. `Next` returns `io.EOF` at
  the stream's end, and `Decoder.Retry` reports the reconnection time the stream's last valid
  `retry` field set. The Decoder decodes the stream as UTF-8 with replacement and holds only the
  line and event it is building, with no size limit, so the caller bounds an untrusted stream
  through its context or transport. `NewEncoder` writes to any `io.Writer` and returns an
  `Encoder`. `Encoder.Encode` writes an `Event` as its `event` and `id` lines, one `data` line for
  each line of `Data` split at CR, LF, and CRLF, and a blank line; `Comment` writes comment lines;
  and `Retry` writes a `retry` field in whole milliseconds. Each call sends its bytes in one
  `Write` and returns a write error unchanged. `Encode` rejects a `Type` or `ID` holding a line
  break, or an `ID` holding NUL, and `Retry` rejects a negative duration; a rejected call writes
  nothing.

## [v0.13.0] - 2026-11-27

A raise sets its event's extension attributes: `EventKind.Raise` takes a trailing
`event.RaiseOptions`, whose `Extensions` the raised event carries. The zero value raises the event
with no extension attributes, as before. A recorder stamps service-wide extension attributes on
every event it emits, from `event.Options.Extensions`; a raise's value wins when a name repeats.

### Added

- `event.RaiseOptions`, which configures one raise. `RaiseOptions.Extensions` sets the raised
  event's extension attributes, keyed by name; the raise copies the map, so a later change to it
  leaves the queued event as raised. A name `Event.Validate` rejects fails the command at
  `Recorder.Emit`, and the sink gets nothing.
- `event.Options.Extensions`, the extension attributes a Recorder stamps on every event it emits,
  keyed by name, when it stamps the id, source, and time. When a raise sets the same name, the
  event carries the raise's value. `NewRecorder` copies the map, so a later change to it leaves
  the recorder as built, and panics on a name `Event.Validate` rejects. A nil or empty map stamps
  none.

### Changed

- **Breaking:** `EventKind.Raise` takes a trailing `event.RaiseOptions`. A raise with no
  extension attributes passes `event.RaiseOptions{}`.

### Migrating from v0.12.0

- **A raise takes one `event.RaiseOptions` value.** Pass the zero value for an event with no
  extension attributes.

  ```go
  // v0.12.0
  kind.Raise(q, subject, data)

  // v0.13.0
  kind.Raise(q, subject, data, event.RaiseOptions{})
  kind.Raise(q, subject, data, event.RaiseOptions{
      Extensions: map[string]string{"correlationid": correlationID},
  })
  ```

- **A recorder stamps service-wide extension attributes.** Set `event.Options.Extensions` to
  stamp them on every event the recorder emits; a raise's value for the same name wins.

  ```go
  rec := event.NewRecorder(sink, source, event.Options{
      Extensions: map[string]string{"layer": "domain"},
  })
  ```

## [v0.12.0] - 2026-11-11

Constructors that take configuration take it as a trailing Options struct, not variadic option
functions: `reactor.New` takes a `reactor.Options`, and `event.NewRecorder` an `event.Options`.
The zero value of each keeps the defaults.

### Added

- `reactor.Options`, which configures a Reactor. `Options.CancelAfter` bounds how long Shutdown
  lets the handling in flight run before it cancels the handlers' contexts; zero cancels them
  only when Shutdown's context ends.
- `event.Options`, which configures a Recorder. `Options.Clock` is the time it stamps, in UTC,
  and `Options.IDs` mints an event id; a nil field keeps its default, `time.Now` and a version 7
  UUID, so setting one field replaces that default alone.

### Changed

- **Breaking:** `reactor.New` takes a trailing `reactor.Options` in place of variadic
  `reactor.Option` values. A call with no option passes `reactor.Options{}`.
- **Breaking:** `reactor.CancelWithin` returns a `time.Duration`, half the drain timeout it is
  given, for `Options.CancelAfter`, in place of an `Option`.
- **Breaking:** `event.NewRecorder` takes a trailing `event.Options` in place of variadic
  `event.Option` values. A call with no option passes `event.Options{}`.

### Removed

- **Breaking:** `reactor.Option` and the `reactor.CancelAfter` option function. Set
  `reactor.Options.CancelAfter`.
- **Breaking:** `event.Option` and the `event.Clock` and `event.IDs` option functions. Set
  `event.Options.Clock` and `event.Options.IDs`.

### Migrating from v0.11.0

- **A reactor's options become one `reactor.Options` value.**

  ```go
  // v0.11.0
  r := reactor.New(src, fn)
  r := reactor.New(src, fn, reactor.CancelAfter(5*time.Second))
  r := reactor.New(src, fn, reactor.CancelWithin(drain))

  // v0.12.0
  r := reactor.New(src, fn, reactor.Options{})
  r := reactor.New(src, fn, reactor.Options{CancelAfter: 5 * time.Second})
  r := reactor.New(src, fn, reactor.Options{CancelAfter: reactor.CancelWithin(drain)})
  ```

- **A recorder's options become one `event.Options` value.** Leave a field nil for its default.

  ```go
  // v0.11.0
  rec := event.NewRecorder(sink, source)
  rec := event.NewRecorder(sink, source, event.Clock(clock), event.IDs(ids))

  // v0.12.0
  rec := event.NewRecorder(sink, source, event.Options{})
  rec := event.NewRecorder(sink, source, event.Options{Clock: clock, IDs: ids})
  ```

## [v0.11.0] - 2026-11-11

A node's place in the graph is declared where it is defined, not in its constructor, and the
System and observers name nodes by their handles. `graph.After` and `graph.In` place a node at
`Define`, `Value`, or `Fresh`; groups stand for their members; and a Monitored failure names the
node that failed.

### Added

- `graph.After`, a Define option that orders a node after each node or group it names, each
  defined earlier. It never builds its target: the edge holds only when the target is in the
  System by another path. A cycle it closes panics, naming its path.
- `graph.In`, a Define option that makes a node a member of a group, and `graph.Graph.Group`,
  which defines a `graph.Group`, a `Ref` that a Build, as a root or as an After target, expands
  to its members in definition order. Nodes and groups share one name space.
- `graph.Option`, the sealed type `After` and `In` return; `Define` takes them variadically.
- `graph.System.Dropped`, which lists each After of a built node that ordered nothing, as a
  `graph.Drop` of the declaring node and its target.
- `graph.Graph.Value`, which defines a node whose value is a fixed value in every Build, `T`
  inferred from its static type, and `graph.Graph.Fresh`, which defines one whose value is a new
  zero `*T` in each Build. Both take Define's options.
- `graph.System.LayerOf`, which returns a node's layer, panicking for a node not in the System,
  a nil handle, or a group; `graph.System.Has`, which reports whether a node is in the System;
  and `graph.System.Dependencies`, a fresh copy of every built node in layer, then definition,
  order.
- `graph.System.String`, which prints the layer table, one line per layer in the form
  `0: config, logger`.
- `graph/graphtest`: `NameErrors` checks each handle field of a struct of node and group
  handles: that it holds a handle, and that its name, lowercased with spaces removed, is the
  field's name lowercased. `CheckNames` reports each failure as a test error.
- `graph`: an observer that panics makes Build panic with a `graph: ` message naming the node,
  carrying the original value and wrapping it when it is an error.

### Changed

- `graph.Graph.Replace` swaps only a node's constructor; the node keeps its After and In.
- `graph.Graph` is safe for concurrent use: Builds may run concurrently, and a describing call
  or `Observe` may run beside one. An observer added during a Build applies from the next Build,
  concurrent Builds may call an observer concurrently, and an observer persists for every later
  Build of its Graph.
- `graph`: `Node.Name` and `Group.Name` return the empty string for a nil or zero-value handle,
  and `System.Get` panics with a `graph: ` message for one. `After` and `In` panic on a nil
  handle, a zero-value literal, or one from another Graph; for a nil handle, the message asks
  whether its definition comes later. Define, Value, Fresh, and Group check everything before
  changing the Graph, so one that panics leaves it as it was.
- **Breaking:** `graph.Graph.Observe` takes `func(graph.Ref)` and calls it with the node's
  handle as each node begins, in place of `func(string)` with its name.
- **Breaking:** `graph.Graph.Define`, `Value`, `Fresh`, and `Group` panic on a name containing a
  comma or a newline, so `System.String`'s table is unambiguous unquoted.
- **Breaking:** `graph.Dependency` gains a `Ref` field, the node's handle; a `Dependency`
  composite literal without field names no longer compiles.
- **Breaking:** `lifecycle`: a `Monitored` value's runtime failure ends the run as
  `run: <node>: <error>`, labelled with its node's name and wrapping the error. A channel
  registered with `Coordinator.Monitor` still reports `run: <error>`.

### Removed

- **Breaking:** `graph.Scope.After`. A node's order-only edges are declared at Define with
  `graph.After`; `Scope` has only `Use`.

### Migrating from v0.10.0

- **`s.After(x)` becomes `graph.After(x)` on the Define line.** Move each order-only edge out of
  the constructor into the node's options; `x` must be defined first. A slice of extra roots
  that one node orders after becomes a group: define it with `g.Group`, add `graph.In(group)` to
  each member, and name the group in the After and the roots.
- **Closures for fixed and fresh values become `g.Value` and `g.Fresh`.**
- **An observer takes a `graph.Ref`.** Read the name with `ref.Name()`, or compare the handle.
- **A name with a comma or a newline must change.**
- **A test that matches `"run: <error>"` for a Monitored value** expects the node's name after
  `run: `.

## [v0.10.0] - 2026-10-13

### Added

- `event` — the CloudEvents 1.0 envelope, on the standard library alone. `Event` carries the
  context attributes and data, and `Event.Validate` reports every way one breaks the
  specification. `Encode` and `Decode` map an Event to and from binary content mode as a
  `Header`, a plain map that converts to a NATS or HTTP header; the time attribute is written in
  UTC as RFC 3339 with nanoseconds, and `Decode` returns it in UTC whatever offset it was written
  with.
- `event.EventKind`, one event a domain raises, its type paired with the Go type of its data.
  `Define` declares one, panicking on a type that breaks `CheckType`, and `EventKind.Raise` adds
  an event of the kind to a `Queue`, whose `Events` and `Err` let a test read what a command
  raised.
- `event.Recorder`, which emits a command's events into the command's own transaction.
  `NewRecorder` builds one over a `Sink` and the service's source; `Recorder.Emit` wraps a
  command's body into the function a transaction runs, and only when the body succeeds stamps
  each queued event with an id, the source, and the time and writes it through the sink. The
  transaction is a type parameter, so the package names no database. The `Clock` and `IDs`
  options set the time and the id a recorder stamps.
- `event.Permanent`, which marks a handler's error as one redelivery cannot fix, and
  `event.IsPermanent`, which reports the mark through further wrapping.

## [v0.9.0] - 2026-10-13

### Added

- `reactor` — joins one source of occurrences to one function for the process lifetime, on the
  standard library alone. `New` returns a `Reactor` from a `Source` and a `Func`; the Reactor is
  a lifecycle component with `Start`, `Shutdown`, `Ready`, and `Err`, so the `lifecycle`
  Coordinator starts it with its layer, drains it before the nodes it uses, reports its
  readiness, and ends the run on its failure. `Start` detaches the handling from the run
  context; `Shutdown` stops the source, waits for the handling in flight, and cancels the
  handlers' contexts once the `CancelAfter` option's period passes (`CancelWithin` derives it from
  a drain timeout). `Draining` returns a handler's drain signal, for a handler that runs in steps.
- `reactor.Every`, a Source that delivers the time on each tick of an interval, and
  `reactor.Wake`, which returns a `Waker`: the same interval source plus `Waker.Nudge`, whose
  calls before a delivery coalesce into one.
- `reactor.Gate`, a quiesce gate: background work holds it with `Shared`, and an operation that
  must run with that work paused holds it with `Exclusive`, each acquisition honoring a context.

## [v0.8.0] - 2026-10-12

### Added

- `lifecycle.ReadyStarter`, the `Starter` that implements `Ready`, which `Coordinator.Checks`
  infers a readiness check from.

### Changed

- **Breaking:** `lifecycle.Coordinator.Checks` holds a `Check` only for a value that implements
  both `Starter` and `ReadinessChecker`, still named by its node, in layer and then definition
  order. A value with `Ready() bool` and no `Start`, such as a node that reads another's state,
  yields no Check; a `Starter` with `Ready` yields one whether or not it implements `Stopper`.
  `lifecycle.Readiness` reports the narrowed Checks. To keep a value's Check, give it a `Start`,
  making it a `ReadyStarter`.

## [v0.7.0] - 2026-10-09

### Changed

- `logging`: the logger `New` constructs writes each record's time in `time.UTC`, whatever
  `time.Local` is, in both the JSON and the text format. A time-valued attribute the caller logs
  is written as the caller built it.

## [v0.6.0] - 2026-10-08

The lifecycle coordinator now runs a computed dependency graph. A program describes its
dependencies as `graph` nodes, each a name and a constructor; a Build constructs what the roots
reach and orders it in layers, and the `Coordinator` starts, watches, and shuts down each value
by the interfaces the value implements. Hand-numbered stages and function fields are gone.

### Added

- `graph` — a typed dependency graph on the standard library alone. `Graph.Define` describes a
  node inertly, `Graph.Replace` swaps a node's constructor for a test's substitute, and
  `Graph.Observe` traces what a Build reaches. `Graph.Build` constructs what its roots reach,
  discovering the edges as the constructors call `Scope.Use` (`Scope.After` orders without a
  value), builds each node once per Build, and returns a `System` whose `Get` returns a node's
  value and whose `Layers` returns the built `Dependency` values in longest-path layers. A
  constructor's error fails the Build labelled with its node's name; wiring mistakes panic.
- `lifecycle.Coordinator.Exec`, which starts the System, runs a function under the run context,
  and shuts down: the one-shot form a CLI command uses. It carries `Run`'s runtime contract:
  readiness, the `OnReady` hooks, and monitored failures.
- `lifecycle.Starter`, `lifecycle.Stopper`, and `lifecycle.Subsystem`, which embeds both: a
  dependency's value takes part in startup and shutdown by implementing them. A value that
  implements neither takes no part.
- `lifecycle.Config`, with `Merge` and `Finalize`, and `lifecycle.Env` with `NewEnv`: the
  `ShutdownTimeout` bounds the whole shutdown, defaults to 10s, and is overridden by
  `<PREFIX>_SHUTDOWN_TIMEOUT`.
- `lifecycle.Readiness`, a node value that reports its Coordinator's `Ready` and `Checks` to
  the nodes that depend on it, such as a health handler. `New` binds every `*Readiness` in its
  System; an unbound one is not ready.
- `lifecycle.Monitored`: a value with `Err() <-chan error` is watched once startup completes,
  and its first non-nil error ends the run as `run:`.
- `lifecycle.Coordinator.Checks` is inferred: a `Check` for each value in the System that
  implements `ReadinessChecker`, named by its node, in layer and then definition order.
- `process/processtest.Run`, which runs the program `Main` built, once, as a `Cmd` says (its
  arguments, standard input, and environment), and returns its `Result`: stdout, stderr, and the
  exit code, separately. A run that stalls past `Failsafe` is interrupted, killed, and fails
  the test.

### Changed

- `lifecycle`: the layers of the `graph.System` replace the stages. Each layer starts once the
  layers below it have, its participants concurrently, and shutdown runs the layers in reverse,
  each concurrently, under one `ShutdownTimeout` budget. The run context, the first failure's
  cancellation, and the error labels (`startup:`, `run:`, `shutdown:`, the dependency's name)
  are as in v0.5.0.
- `lifecycle`: `Monitor` remains, for a channel outside the graph; the Coordinator watches it
  beside the `Monitored` values.
- **Breaking:** `lifecycle.New` takes `(sys *graph.System, cfg Config)` and panics on a nil
  System, a `ShutdownTimeout` that is not positive, or a `Readiness` already bound to another
  Coordinator. The zero `Coordinator` is no longer usable.
- **Breaking:** `lifecycle.Coordinator.Run` takes only its context; the drain timeout is
  `Config.ShutdownTimeout`.
- **Breaking:** `lifecycle.Coordinator.Checks` lists the System's values that implement
  `ReadinessChecker` instead of the checks declared on `Service`.
- **Breaking:** `lifecycle`: shutdown calls `Shutdown` on a participant whose `Start` failed, so a
  dependency constructed but not started leaks nothing. v0.5.0 shut down only services whose
  `Start` succeeded. The start error remains the error reported.
- **Breaking:** `lifecycle`: a `Run` whose context ended before startup starts and stops
  nothing.

### Fixed

- `lifecycle.Coordinator.Run` reports a monitored failure that wraps `context.Canceled` as a
  `run:` failure. v0.5.0 read the run context's cause and took such a failure for the clean
  stop.

### Removed

- **Breaking:** `lifecycle.Coordinator.Add` and `lifecycle.Service`. A participant is a graph
  node whose value implements `Starter`, `Stopper`, or `Subsystem`.
- **Breaking:** the stages and `lifecycle.StageRoot`. A node's place in the order is computed
  from what it uses.
- **Breaking:** `lifecycle.Coordinator.OnStartup` and `lifecycle.Coordinator.OnShutdown`.

### Migrating from v0.5.0

- **The stage table becomes graph nodes.** Define a node per service whose constructor uses
  the nodes it depends on, build the System from the roots, and pass it to
  `lifecycle.New(sys, cfg)`. A service at `StageRoot` becomes a node that uses everything it
  serves; `Scope.After` orders a node without its value.
- **The hooks become layer-0 nodes.** A bracketing value, such as telemetry, is a node that
  every other node uses or orders after, whose value implements `Starter` for the `OnStartup`
  work and `Stopper` for the `OnShutdown` work.
- **`lc.Monitor(x.Err())` becomes `Monitored`.** A value with `Err() <-chan error` is watched
  without a call; `Monitor` remains for a channel outside the graph.
- **`Run(ctx, timeout)` becomes `Run(ctx)`.** Load a `lifecycle.Config` and finalize it with the
  program's environment prefix; the timeout is its `ShutdownTimeout`.

## [v0.5.0] - 2026-09-30

The closing review of the storage suite: correctness fixes across the lifecycle, the loader,
and the integration toolkit; a stricter configuration load; and documentation that states
each contract once, on its symbol, with each package comment listing the exports.

### Added

- `config.SetFromEnv` applies one environment override to a tri-state (pointer) field through a
  parse function such as `strconv.Atoi`. `SetDurationFromEnv` is now its `Duration` form.

### Changed

- **Breaking:** `config.Load` rejects, in any of the four files, a key the configuration type
  does not declare and data after the top-level value. Every file decodes into the same type, so
  a stray or misspelled key in `config.json` or `secrets.json` now fails the load instead of
  being ignored.
- **Breaking:** `config.EnvName` returns `""` when the prefix is empty or empty once sanitized;
  it previously composed the name from the parts alone. An empty name reads as no override, so
  an empty prefix disables every override without a guard, and a whitespace-only `EnvPrefix` no
  longer derives `ENV` as `EnvVar`. `logging.NewEnv` drops its own guard accordingly.
- **Breaking:** `config.Load` fails an environment value containing `/`, `\`, or `..`. It also
  fails an `OverlayPattern` that drops the stem or the environment, which would resolve both
  overlays, or every environment, to one file.
- **Breaking:** `lifecycle.Coordinator.Run` panics on a drain timeout that is not positive,
  which would time out every drain.
- `lifecycle`: the zero `Coordinator` is ready to use; `New` remains.
- `lifecycle`: the first startup failure cancels the run context at once, so the rest of its
  phase can stop early. `Run` drops from its error the errors that wrap `context.Canceled` and
  arrive once the run context is cancelled and a failure is on record: they are consequences of
  the first failure.
- `process/processtest`: `Launch` appends its race option to the parent's `GORACE` instead of
  replacing it.
- Each package comment lists the package's exports, and each contract is stated once, on its
  symbol.

### Fixed

- `lifecycle`: a startup failure drained with the run context still live, so work a started
  service left running on it kept running through the drain.
- `lifecycle`: a signal during startup made `Run` return the cancellations of the Starts that
  honored it. A startup cut short only by the signal context's cancellation now drains as a
  clean exit, and `Run` returns nil when the drain is clean.
- `config`: an empty file fails its load as `empty file` rather than a bare `EOF`, and malformed
  data after the top-level value keeps the decoder's error.
- `process/processtest`: `Stop` failed the test when the process had exited on its own and was
  reaped before `Exited` reported it.
- `process/processtest`: `Forwarder` dialed the backing service in its accept loop, so a target
  that never answered stalled every later connection and `Sever`.
- `process/processtest`: `Forwarder.Restore` without a prior `Sever` failed on the address in
  use. It is now a no-op while the forwarder is listening, and concurrent calls restore once.
- `config`: a number in exponent form for a `Duration` no longer reports itself as a fraction.

### Removed

- **Breaking:** `processtest.Forwarder.Close`, which was identical to `Sever`. `Forward`
  registers the cleanup, and a test that severs early calls `Sever`.

## [v0.4.1] - 2026-09-07

### Fixed

- `process/processtest`: `Main` resolves the module root as the suite package's own module.
  It listed modules, which under a multi-module `go.work` is every module, so a suite in a
  workspace of sibling checkouts failed to build its program before any test ran.

## [v0.4.0] - 2026-09-07

The integration toolkit beside `process`. A library whose infrastructure is exercised by
integration testing ships its toolkit beside it, and the reference service's harness proved
the runner and the relay process-level: they move here from the service, their API as built.

### Added

- `process/processtest` — runs a program as the binary and drives it only through the seams a
  terminal or an orchestrator uses: `Main` builds one main package per suite run with the race
  detector, `Launch` runs it as a subprocess with a composed environment and captured output,
  `Process.Await` waits on an observable condition and fails with the output if the process
  exits first, `Process.Stop` interrupts it and returns the exit code, and `FreePort` and
  `WaitFor` sit beside them. `Forwarder` is a loopback TCP relay between the process and a
  backing service, the seam a test injects an outage through: `Sever` refuses new connections
  and drops the open ones, `Restore` listens again on the same address. Hermetic: the package
  proves itself on the unit tier against its own test program.

### Fixed

- `config`: the overlay-pattern probe filename typo (`proble.json` → `probe.json`); the probe is
  a throwaway input to the format-verb check, so behavior is unchanged.

## [v0.3.0] - 2026-08-24

The pre-infrastructure main sequence is now a package. Every composition root in the standard
carried the same signal wiring and exit-code convention inline; `process` holds it once, so the
convention cannot drift between a program's binaries.

### Added

- `process` — the parts of a binary's main sequence that run before the program's own
  infrastructure exists: `SignalContext` builds the signal-derived root context, `Fail` and
  `Usage` report to a writer when no logger exists yet, and `ExitOK`/`ExitFailure`/`ExitUsage`
  fix the exit-code convention the reporters return.

### Changed

- The module builds on Go 1.27 (from 1.26), aligning it with the rest of the standard's
  modules.

## [v0.2.0] - 2026-08-21

The lifecycle coordinator now starts and stops services in stages: a subsystem declares its
name, its stage, and its lifecycle members once, and the coordinator owns staged startup,
reverse-stage drain, and named readiness.

### Added

- `lifecycle.Service` and `Coordinator.Add` — a service declares a `Name`, a `Stage`, and
  optional `Start`, `Shutdown`, and `Check` members. Numbered stages start ascending with a
  barrier between stages, and services within a stage start concurrently; `StageRoot` reserves
  the request edge, started after every numbered stage and drained first. The drain runs the
  stages in reverse and calls `Shutdown` only on services whose `Start` succeeded. `Add` panics
  on an empty or duplicate name, a negative stage, a service declaring none of its three
  members, and registration after `Run`.
- `lifecycle.Check`, pairing a readiness check with the name the probe reports for it, and
  `Coordinator.Checks`, returning the services' checks in start order. `Check` moves here from
  `go-web-sdk`, so application-generic code can name its readiness checks without importing the
  web SDK.

### Changed

- `lifecycle`: the hooks bracket the service stages — `OnStartup` hooks complete before the
  first stage starts, and `OnShutdown` hooks run after the last stage drains. A coordinator
  with no services behaves as in v0.1.0; the hook contracts are unchanged.

## [v0.1.0] - 2026-08-19

The first release of the base SDK: the `config`, `lifecycle`, and `logging` packages. The module
depends on the standard library alone.

### Added

- `config` — the layered configuration loader: a generic `Load` over the `config.Config[T]`
  merge/finalize contract, reading a base file, an environment overlay, secrets, and a secrets
  overlay; structured environment-variable overrides composed by `config.EnvName` and applied in
  `Finalize`; `config.Duration` and `SetDurationFromEnv` for duration fields.
- `lifecycle` — the process lifecycle coordinator: concurrent startup hooks, a non-monotonic
  readiness signal, monitored runtime failure, and a two-phase timeout-bounded graceful drain;
  `lifecycle.ReadinessChecker` for subsystems that expose their own readiness.
- `logging` — construction of the process `*slog.Logger` from a configuration that takes part in the
  layered load: `Level` delegating its vocabulary to `slog`, `Format` selecting the handler, and the
  writer as a parameter to `New`.

[Unreleased]: https://github.com/standards-lab/go-core/compare/v0.15.0...HEAD
[v0.15.0]: https://github.com/standards-lab/go-core/compare/v0.14.0...v0.15.0
[v0.14.0]: https://github.com/standards-lab/go-core/compare/v0.13.0...v0.14.0
[v0.13.0]: https://github.com/standards-lab/go-core/compare/v0.12.0...v0.13.0
[v0.12.0]: https://github.com/standards-lab/go-core/compare/v0.11.0...v0.12.0
[v0.11.0]: https://github.com/standards-lab/go-core/compare/v0.10.0...v0.11.0
[v0.10.0]: https://github.com/standards-lab/go-core/compare/v0.9.0...v0.10.0
[v0.9.0]: https://github.com/standards-lab/go-core/compare/v0.8.0...v0.9.0
[v0.8.0]: https://github.com/standards-lab/go-core/compare/v0.7.0...v0.8.0
[v0.7.0]: https://github.com/standards-lab/go-core/compare/v0.6.0...v0.7.0
[v0.6.0]: https://github.com/standards-lab/go-core/compare/v0.5.0...v0.6.0
[v0.5.0]: https://github.com/standards-lab/go-core/compare/v0.4.1...v0.5.0
[v0.4.1]: https://github.com/standards-lab/go-core/compare/v0.4.0...v0.4.1
[v0.4.0]: https://github.com/standards-lab/go-core/compare/v0.3.0...v0.4.0
[v0.3.0]: https://github.com/standards-lab/go-core/compare/v0.2.0...v0.3.0
[v0.2.0]: https://github.com/standards-lab/go-core/compare/v0.1.0...v0.2.0
[v0.1.0]: https://github.com/standards-lab/go-core/releases/tag/v0.1.0
