# Protocol and configuration tables

[简体中文](04-contracts-tooling.md) · **English**

## From protocol definition to handler

1. Declare messages, groups and `service/rpc` methods in Protobuf in the protocol source directory. Each request type maps to one method. Response types can be reused. A message number is calculated from the group number and the field number within that group.
2. Run the generation script for Go message types, the message catalog and the language-neutral `catalog.json`. Add `-rpc` for targeted RPC callers, `-remote` for RPC receiver interfaces and registration functions, or `-forward <service>` for that service's gateway forwarding component. The project writes the business methods.
3. During assembly, `ConfigureProtocol(catalog, serviceBindings)` assigns a service type to each protocol component. The template walks the generated catalog and assigns all client-facing components to gateway, so business code does not need a second list of method names. Register components and call `Start`. The framework checks the methods assigned to this service, route capitalization, and request and response types. [Protocol tools and commands](../../examples/protocol/README.en.md)

The client uses the same catalog to encode numeric routes. The handshake does not send a business route dictionary. Responses and pushes both carry message numbers. A request sequence number correlates a single call. Unknown numeric requests receive an error, unknown notifications are dropped, and malformed packets are handled as format errors. There is no protocol version negotiation. Release compatible client and server versions together.

## From table export to hot reload

The template uses Luban to generate Go types and JSON and writes a data manifest at build time. At runtime the project supplies the manifest, data directory, decoder and validation function to `tables.Module`. The server reads the exports without running Luban.

```mermaid
flowchart LR
    Load["Read the manifest and verify the files"] --> Decode["Decode tables and prepare derived data"]
    Decode --> Validate["Validate content and relationships between tables"]
    Validate --> Publish["Publish the complete configuration in one step"]
    Publish --> Read["Take one snapshot for a business operation"]
```

If preparation or validation during `Reload` fails, the old configuration remains active. Once reload succeeds, new operations use the new version and existing snapshots remain valid. Each process reloads independently. The project decides whether to update live business objects. [Configuration table integration](../implementation/tables-guide.en.md)
