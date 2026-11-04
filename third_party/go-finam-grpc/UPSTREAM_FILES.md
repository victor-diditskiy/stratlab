# Upstream file and symbol allowlist

Base: `Ruvad39/go-finam-grpc` v0.8.1, commit
`a3782385ff8f36a8a305ea441baac7728cfb611a`.

| File | Used surface |
|---|---|
| `account.go` | Account unary methods used by live and offline consumers |
| `account_stream.go` | Account stream adapter |
| `asset.go` | Asset/schedule unary methods used by the robot |
| `bar_stream.go` | Bar stream adapter and lifecycle |
| `cast.go` | Decimal/time conversions used by consumers |
| `client.go` | Client construction and selected service constructors |
| `errors.go` | gRPC stream error classification |
| `logger.go` | Fork-local logging boundary |
| `marketdata.go` | Bar history and bar value conversion used by price consumers |
| `options.go` | Client endpoint, timeout, keepalive and logger options |
| `order.go` | Order unary API and order construction |
| `order_stream.go` | Order stream adapter and lifecycle |
| `token.go` | Auth RPC and per-RPC credentials; refresh ownership is local |
| `trade_stream.go` | Trade stream adapter and lifecycle |

`quote_stream.go`, `orderbook_stream.go`, `order_trade_stream.go`, examples and unrelated
services are intentionally excluded. Add a source file or symbol only after identifying
the in-repository consumer that requires it.
