# Local NATS and etcd on Windows

[简体中文](local-services.md) · **English**

[Test-LocalServices.ps1](../../scripts/Test-LocalServices.ps1) starts one NATS server and one etcd server for the framework's loopback example. This local NATS instance allows anonymous connections. When running the game template, use its user configuration. Only one instance can listen on the same port. [Template NATS setup](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/nats.en.md)

## Pinned versions and sources

Download the Windows amd64 releases. Before extracting them, use `Get-FileHash` to compare their SHA-256 checksums with the publishers' manifests. The script expects [NATS Server 2.15.1](https://github.com/nats-io/nats-server/releases/tag/v2.15.1) and [etcd 3.5.34](https://github.com/etcd-io/etcd/releases/tag/v3.5.34).

Paths below are relative to the parent of the framework repository. Extract each official release into its corresponding directory.

- `.tools/nats-server-v2.15.1-windows-amd64` holds the NATS executable and accompanying files.
- `.tools/etcd-v3.5.34-windows-amd64` holds etcd, etcdctl, etcdutl and accompanying files.
- `.runtime/local-services` holds generated configuration, logs and etcd-data. Keep these local files out of the framework repository.

## Start and check both services

Open PowerShell 7 at the framework repository root and run

```powershell
& .\scripts\Test-LocalServices.ps1
```

The script checks the ports, generates configuration and starts both processes. It polls etcd's HTTP health endpoint with a 20-second readiness deadline, checks the NATS PING/PONG exchange and runs `etcdctl endpoint health`. On exit, it stops the processes it started and keeps the configuration, logs and etcd data. If a port is occupied, it fails before starting anything.

## Start services manually and leave them running

First run the script above to generate and verify the configuration. Then use two terminals.

```powershell
# Terminal 1, from the parent of the framework repository
& .\.tools\nats-server-v2.15.1-windows-amd64\nats-server.exe -c .\.runtime\local-services\nats.conf
# Terminal 2, from the same working directory
& .\.tools\etcd-v3.5.34-windows-amd64\etcd.exe --config-file .\.runtime\local-services\etcd.yaml
```

Stop the processes in their respective terminals when finished. Running the verification script while they are active will fail because their ports are occupied.

| Purpose | Address | Limits |
| --- | --- | --- |
| NATS Core | nats://127.0.0.1:14222 | No JetStream, monitoring port or cluster routes. Up to 64 connections, 1 MiB per message and 4 MiB pending per connection. |
| etcd client | http://127.0.0.1:12379 | Single node, loopback only |
| etcd peer traffic | http://127.0.0.1:12380 | Single node, loopback only |

Both services are for local testing. They lack production authentication and TLS. Other processes on the same machine can access loopback services. Keep real sensitive data out of this setup.

NATS logs rotate at about 1 MiB and retain up to two rotated files. Each etcd log is 1 MiB, with up to two backups and one day of retention. The etcd backend quota is 128 MiB. Two WAL files and two snapshots are retained, with a snapshot every 1,000 commits and compaction using a one-hour history window. WAL preallocation and similar costs fall outside the backend quota, so the directory can exceed 128 MiB. Monitor disk use during extended runs. The setup does not delete the database automatically. [NATS logging configuration](https://docs.nats.io/reference/config/)
