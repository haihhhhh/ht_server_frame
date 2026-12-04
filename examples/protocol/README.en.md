# Example protocol

[简体中文](README.md) · **English**

## Shared message IDs and RPC declarations

`schema/catalog.proto` uses two levels of message fields to define groups. These catalog messages describe the protocol. They are never sent as envelopes.

```proto
message Messages { BasicMessages basic = 1; }
message BasicMessages {
  HelloRequest hello_request = 1;
  HelloResponse hello_response = 2;
  Notification notification = 3;
}
```

The generator computes each ID as `group field number × 256 + field number within the group`. The example gives IDs 257, 258 and 259. At both catalog levels, use ordinary message fields numbered 1–255. Repeated fields, maps and oneofs are unsupported there. Fields inside a gameplay message are not subject to this 255 limit.

In `hello.proto`, `service Greeting { rpc Hello(HelloRequest) returns (HelloResponse); }` pairs the types without enabling gRPC. A message can be a response or a push without a special push flag. Each request type identifies one declared method. Methods may reuse a response type.

The BAT and SH scripts generate `.pb.go` files, `catalog.gen.go` (including `NewProtocolCatalog`) and the language-independent `catalog.json` list of IDs, types and methods. Git ignores the outputs. The tool reads protoc's descriptors to detect duplicate IDs, types or routes, request types used by multiple methods, unregistered request or response types, and streaming methods. It uses protoc's parser and does not generate gameplay handlers.

With `-rpc -forward Player`, the generator also writes a gateway forwarder for `Player` in `rpc.gen.go`. Register it under the protocol service name `Player` and pass the current App and the project's forwarding function. Each generated method uses `app.HandleRequest` with `app.ClientSession` to check the connection's login identity before invoking that function. The project selects the target node and implements the game logic.

The catalog, internal RPC helpers and gateway forwarder each have a fixed [Go template](../../tools/protocol/templates/). The generator embeds them with `go:embed`. Edit the template and rerun generation to change the output format.

If an existing file has the expected name but lacks the corresponding generated-file marker, generation stops without clearing the directory. Marked generated files can be overwritten. Keep business code outside the output directory. For a separate sibling protocol repository, for example, run:

```bat
scripts\Generate-Protocol.bat -schema ..\protocol -out common\protocol\generated -catalog mygame.Messages
```

On Linux pass the same options to `sh scripts/Generate-Protocol.sh` using Linux paths. The tool compiles the top-level `.proto` files in the source directory. Protoc resolves their imports, and the build that owns an imported file generates its code. The catalog message's `go_package` determines the metadata package name. Keep the files in the output directory in the same Go package. The generator imposes no client language.

In the process serving the greeting method, first register a component named `Greeting`, then give the App the catalog. Here `cfg` is the `app.Config` used to construct that App.

```go
catalog, err := protocol.NewProtocolCatalog()
if err != nil {
    return err
}
if err = application.ConfigureProtocol(catalog, map[string]string{"Greeting": cfg.ServerType}); err != nil {
    return err
}
```

`protocol` is the example's generated package. Every process using this catalog should map `Greeting` to the same serving type. At startup the framework checks that the methods assigned to the local process are registered, with the right case and request and response types. Deploying compatible remote versions is the project's responsibility.

See the [game template's gateway handlers](https://github.com/haihhhhh/ht_server_game_template/tree/master/servers/gateway/internal/handler) for client-facing methods. The [template development guide](https://github.com/haihhhhh/ht_server_game_template/blob/master/docs/development.en.md) walks through adding one.

Once enabled, the decoder maps incoming numeric IDs to Pitaya component routes. The response encoder prefixes registered messages with a two-byte, big-endian ID. A push gets its ID from its message type. The recipient decodes with the same catalog. Internal RPC uses its own message types. String routes can also dispatch, but an unregistered response type passes through unchanged. Register that type if the client expects the numeric wire format.

| Packet | Wire format |
| --- | --- |
| Response | Pitaya response header (including the request ID) + `uint16` message ID + Protobuf body |
| Push | Pitaya push header + `uint16` numeric route + Protobuf body |

Framework errors use message ID 0, Pitaya's error flag and a native `protos.Error` payload. `Catalog.DecodeServer` returns the ID and the payload with the ID removed. The server does not compress outbound payloads, populate the Pitaya route dictionary or add anything to the handshake.

Clients may zlib-compress the body and set bit `0x10` in the Pitaya message header. The same limit applies to numeric and string routes. Each WebSocket message carries one Pomelo packet. Both its transmitted size and its size after decompression must fit `Config.MaxMessageBytes` (64 KiB by default). Count the four-byte Pomelo header, the message header as sent by the client (including the route) and the body. Exclude the WebSocket frame header and any route name the gateway substitutes internally. Exactly the limit is allowed. If decompression would exceed it, the gateway stops decompressing and closes the connection.

For an unknown numeric ID with a valid header, the framework skips body decompression. It drops an unknown Notify. For an unknown Request it returns an error using the original request ID and keeps the connection open. Each decoder logs unknown IDs at most once per five seconds. Truncated or invalid headers are format errors. The handshake neither distributes the mapping nor checks the protocol version. Clients must update their catalog when the protocol changes.

Generate into the ignored `examples/protocol/generated/` directory before building clients that import the example protocol. Projects using only the framework library do not need protoc.

## Windows

Download `protoc-25.1-win64.zip` from the [Protobuf release](https://github.com/protocolbuffers/protobuf/releases/tag/v25.1), extract it and point `PROTOC_BIN` to its `protoc.exe`. From the framework root in CMD run:

```bat
scripts\Install-ProtocolTools.bat -protoc-source "%PROTOC_BIN%"
scripts\Generate-Protocol.bat
```

The scripts use Go from PATH. Set `GO_BIN` to select another Go executable. For automation, run `set PROTOCOL_NO_PAUSE=1` to skip the keypress. The scripts preserve failure exit codes. Use `call` when invoking them from another BAT file.

## Linux

Download protoc 25.1 for the machine's architecture from the same release. Extract it, set `PROTOC_BIN` to the executable and run from the framework root:

```sh
chmod +x "$PROTOC_BIN"
sh scripts/Install-ProtocolTools.sh -protoc-source "$PROTOC_BIN"
sh scripts/Generate-Protocol.sh
```

The installer builds `protoc-gen-go` on Linux. It does not use a Windows executable. Set `GO_BIN` if Go is outside PATH. The shell scripts use LF line endings and need no extra execute permissions when invoked with `sh`.

## On both platforms

- The installer copies protoc into the project and builds the pinned plugin, reusing a matching plugin if present. It downloads missing Go dependencies using the local proxy settings. Pass `-offline` to use cached modules only. It does not automatically download a Go toolchain or upgrade runtime libraries.
- Both platforms run the same Go tool under `tools/protocol` for version checks and generation. The scripts change to the project root without changing the parent terminal's PATH.
- After editing `schema/*.proto`, run `Generate-Protocol`. Explanatory comments in the generated code are in Chinese. Generated markers, versions and Deprecated markers are preserved. The command-line version `libprotoc 25.1` and the generated header's `v4.25.1` identify the same compiler.
- The scripts do not pull repositories or remove old files in bulk. When deleting a protocol, remove its obsolete `.pb.go` file from `generated/`. If removing a Protobuf field inside a message, use `reserved` for its old number and name so a reader cannot misinterpret it later. Catalog message IDs are separate. Keep both ends on the same catalog when renumbering messages. Commit the `.proto` sources and tooling, and keep handwritten handlers outside `generated/`.

## Receive and send an internal Greeting.Hello RPC

After preparing the tools, run these commands from the framework root. `-rpc` generates caller methods. Adding `-remote` also generates a receiver interface and registration function. The second command builds the [handwritten receiver](greeting/receiver.go). The build tag is specific to this example. Your own components do not need it.

```sh
go run ./tools/protocol generate -rpc -remote
go build -tags protocol_rpc ./examples/protocol/greeting
```

**Receiver.** Suppose the greeting service runs in a process of type `backend`. Implement `Handler.Hello` and call the generated registration function before the process starts. Here `protocol` is the generated package.

```go
type Handler struct{ component.Base }

func (*Handler) Hello(_ context.Context, request *protocol.HelloRequest) (*protocol.HelloResponse, error) {
    return &protocol.HelloResponse{Greeting: "Hello, " + request.GetName()}, nil
}

func Register(application *app.App) error {
    return protocol.RegisterGreetingRemote(application, &Handler{})
}
```

The registration function accepts the generated `GreetingRemote` interface. If `Hello` returns a different message type, the registration line will not compile. It passes the component name `Greeting` to `App.RegisterRemote`, so Pitaya dispatches the internal request normally. Gameplay logic stays in `Handler.Hello`.

Use the Go method name from the generated interface. For example, protocol method `get_value` becomes `GetValue`. If a name clashes with a Pitaya lifecycle method, the receiver interface uses a name with an `RPC` suffix. Registration preserves the original route spelling.

**Caller.** Once the project has selected a target instance `backendID`, call the generated method:

```go
greetingRPC, err := protocol.NewGreetingRPC(application, "backend")
if err != nil {
    return nil, err
}
return greetingRPC.Hello(ctx, backendID, &protocol.HelloRequest{Name: "Alice"})
```

The method sends one `RPCTo` to `backend.Greeting.Hello` on the specified instance. A successful response is `HelloResponse{Greeting: "Hello, Alice"}`. The target process must have registered the receiver. Call the example's `Register` from that backend's setup code.
