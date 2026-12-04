# Next major version roadmap

[简体中文](TODO.md) · **English**

This list covers the framework and the [game server template](https://github.com/haihhhhh/ht_server_game_template/blob/master/README.en.md). It separates planned work from designs that need a concrete use case and checks that need a release or production target. No release date has been set.

## Priorities

- [ ] **Operations console (GM).** Provide a management entry point and an integration example at the project level. Define who may perform each operation, which service executes it, and where the operator can see the result. The existing per-process console is for development and troubleshooting. Exposing it directly would not provide the access controls an operations team needs.
- [ ] **Design multi-process table updates alongside the operations console.** Start with a single task: after publishing a table bundle, an operator should be able to see which processes have switched and which still use the old version. Each process can already validate its tables and extensions and switch them together. Whether versions may coexist briefly, and what to do when only some processes succeed, are still open.
- [ ] **Design offline character profile reads.** Start with a friend viewing a character's profile. Decide which fields are visible, how stale they can be, and how quickly an online name change should appear. The full player object is released on logout. Decide whether to cache a profile once the read requirements are clear.

## Deferred design questions

| Topic | Current behavior | When to revisit it |
| --- | --- | --- |
| A cross-process request times out | The remote action might already have happened. For example, a world boss might have lost health before the reply was lost. Retrying could apply the damage twice. The framework does not replay these requests automatically. | Identify what a real caller needs to know and which actions may safely continue. Compare party invitations, multiplayer building, matchmaking cancellation and broadcasts across gateways before proposing a shared interface. |
| Live trading between players on different game nodes | Each player's loop orders that player's actions. Neither loop alone can guarantee that both sides complete the same trade after a disconnect or restart. | With actual trading rules, design how to prevent item loss and duplication while retaining asynchronous database writes. The cross-process protocol and recovery procedure are still open. |
| Failover and live migration of stateful nodes | New nodes can take players with no current owner. If an assigned node disappears, ownership does not transfer automatically. A write from the old node can still arrive after routing has changed. | Define normal handoff and takeover after a network failure. Specify where old writes are stopped and which saved state the new owner loads. Fixed groups and leases are candidates. |
| Recovery after a failed save | A write timeout can leave the result unknown. Confirmed loss of game data that should have been saved is a highest-severity incident. There is no general guarantee that the framework can reconstruct a failed write. | Revisit automatic recovery when a project has a reliable source for recovery and can determine whether a change was written. No implementation is scheduled. Offline profile reads are a separate design question. |

## Release and deployment checks

| Trigger | What to verify |
| --- | --- |
| A versioned Go module release is ready | Fetch and build that version from an independent consumer project, with no sibling framework checkout or local `replace`. |
| A project sets production capacity targets | Measure concurrent players, typical request frequency and acceptable latency on the target hardware. Local load measurements alone cannot establish production capacity. |
| A project sets data loss and recovery time targets | Restore a real backup into an isolated environment. Verify both player and shared state against the two targets. |
| A deployment needs Kubernetes rolling updates or automatic scale-in | Verify that the platform termination path drains the gateway, saves backend state and releases ownership. Observe existing connections during the change. The single-node gateway update and rollback exercise checked new handshakes at each stage. |

Other topics depend on demand: a second database backend, editing login channels online, and client protocol version negotiation. Measure a bottleneck before adding per-route rate limits, changing request queues or optimizing bulk ID generation.
