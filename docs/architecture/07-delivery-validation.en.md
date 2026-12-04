# Build and run

[简体中文](07-delivery-validation.md) · **English**

## Build the framework and examples

Use Go 1.27.2 as declared in `go.mod`. Run `go mod download` from the repository root. Applications using the library can import the packages they need. To build the entire repository, first install the pinned generation tools listed in the [protocol example](../../examples/protocol/README.en.md) and run the `Generate-Protocol` script for your platform. After generating the protocol on Windows, run

```sh
go build -mod=readonly ./...
```

When checking all packages and test dependencies from the standalone framework repository on Linux, `-mod=readonly` may report a missing `github.com/prometheus/procfs` checksum in the framework's `go.sum`. The companion template maintains its own dependency manifest and provides a [Linux build script](https://github.com/haihhhhh/ht_server_game_template/blob/master/scripts/Build.sh) for the game services.

The [loopback cluster example](../implementation/cluster-guide.en.md) shows how to start NATS, etcd, the gateway and the backend in order and how to send the first message with the client. It uses separate local services and does not require MySQL.

## Run the game template

Place the template, framework, protocol source and table source in sibling directories. Generate the artifacts from matching protocol and table versions, then use the template's build scripts to compile gateway, account, game, world and the example client. Prepare MySQL and service credentials. Start world for gameplay that uses a shared Boss. See the [template getting started guide](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/getting-started.en.md). The template also includes a [gateway build workflow](https://github.com/haihhhhh/ht_server_game_template/blob/master/.github/workflows/build-gateway.yml). Trigger it manually to build an offline Linux/amd64 gateway image archive with the revisions of all four repositories. The operator deploys the result.

## Change service versions

Keep message numbers, fields and table versions compatible across client and server. Template services initialize database tables from their current GORM models at startup. Before rolling back a binary, check that the target version can read existing data and configuration.

For a normal shutdown, use the service's `stop` command and wait for cleanup to finish. An unreachable backend may still have writes in flight. Before removing business ownership manually, confirm the old process has stopped and address outstanding writes, then follow the project's recovery procedure. [State ownership boundaries](10-state-saving.en.md)
