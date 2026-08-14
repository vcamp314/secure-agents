# Protobuf API contracts

Shared `.proto` definitions for future HTTP/gRPC clients. Day-1 CLIs do not
require generated stubs.

```bash
# From repo root (requires buf CLI):
buf lint
# Codegen will be wired when HTTP/gRPC entrypoints are added (see buf.gen.yaml).
```
