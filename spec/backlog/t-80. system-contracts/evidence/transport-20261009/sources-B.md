# ST-TRANSPORT — зафиксированные входы B

Source snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Локальные пути читаются из указанного Git-объекта. Ни один runtime test, broker, сеть или БД не запускались.

## Локальные файлы

| SHA-256 | Путь |
|---|---|
| `d3c3db76277a71f0deb0d2222b0b028e10036714321d834c38808a684b9bc180` | `internal/finam/client/services.go` |
| `69f976c8a0756e101c680460e2ccd2679bf0b311946ebcd67414d9de8f67fae9` | `internal/finam/client/refresh.go` |
| `7817f312868ebe97f82bcfb87c79a251f70f420b4c8a4a7f1ebd3c881e73753a` | `internal/price/provider/adapter.go` |
| `effe83920bb291d1fb8fde659003f5771743cf02df481bec2a6c4f405919d1b9` | `internal/price/provider/realtime_provider.go` |
| `2ac4e2b9a39022308bd1eb3cb9c6f0c5657fc376cedd54c9189752e1b91185f0` | `internal/trading_robot/brokerretry/brokerretry.go` |
| `b53c50bcce6511af360a5214616909b9392d4839722afa880c67b7ab3538e874` | `internal/trading_robot/engine/engine.go` |
| `6078e26f0fe9886346a03cf1c39af5e682f5c01428d92903e7b6e93eeb4f6ab2` | `internal/trading_robot/position/book_recovery.go` |
| `6bdb52ab09634370e33966224633eb8ebbbe19ebab370db4c8fee1edc3c87701` | `internal/trading_robot/position/trade_recovery.go` |
| `7b705f06871daa37254f2ccb3e34ec2946fd11e3dac02a331339aa05aefbce87` | `internal/trading_robot/supervisor/runner.go` |
| `392f49b5cf9c106d24bf8c19368f9954305b41d32c6f3f49626463cc695784e0` | `internal/di/factory.go` |
| `2cbd0107be1c72ba34a66300d4b3a7564fba95c337dba6607603548a65d2fd3e` | `internal/di/robot_process.go` |
| `fa8d33a67574c868acde8bdc9ac2c14818bc78f59319ad02a6de338b7871791e` | `internal/di/container.go` |
| `5c242c642ab4bb9099ae873f0341a35f180857e8b60491cc4091e85d8778f9ab` | `internal/trading_robot/order_stream/real_order_streaming.go` |
| `0d0af34edab563342837ba7ed5589315ed1ce9e6d85168242af24fb228b2585b` | `internal/trading_robot/order_stream/real_trade_streaming.go` |
| `2a95024c7b825d72a9eb64b6256a836fdbeaa87a225f1aabee7592c76698cdf3` | `internal/trading_robot/order_stream/order_stream_provider.go` |
| `03fec5526659589723adcabfaa8e04990306f1cabff061d7fdecde4f157207c8` | `internal/trading_robot/order_stream/trade_stream_provider.go` |
| `0b5f3d179c0daa5e77d94a613e6660b8fe26e282534e936f30949d2acc623775` | `internal/account_stream/account_streaming.go` |
| `bfdc3dddd4060867f1690b2c0eba603b20d9d5374686bce4f634b70462af5d31` | `internal/account_stream/account_stream_provider.go` |
| `5429031603276f0c891661425a9a15d5d77179c94d3363253e0a6bd7f0297757` | `internal/account_stream/frame.go` |
| `631c15705b10ae0b3fe29ea232f9058f82f760aff236938df164d38e618f2243` | `internal/trading_robot/account_reconciler/coordinator.go` |
| `0fb40d1b514cb7e99aaa1f62b2961d124b3b4931521fddf29c3698c6416fad24` | `go.mod` |
| `e02b4e25fef2dcae1bf7f5ed507af35065b4356fac44222666ec5aa78e59d109` | `go.sum` |
| `e22148e9ca0c897cc375b2f246f97c58cb14a8e2812fdf8644f65f803fe75872` | `docs/robot/price-provider.md` |
| `569989de5afc2d6518ab496fb0b20967dc0af3c11215a8509b058fc6b33ab6f5` | `spec/archive/t-24. multi-robot/requirements.md` |
| `1ebc7345ce5f62bb9071afd7e497a844ed67280a36cc30affc81fc2690e228d1` | `spec/archive/t-24. multi-robot/final-verification.md` |
| `2215ddb3b0ad45e000ee3380c1af98eef65b02be7716b365727a0dd0069ce98e` | `spec/archive/t-25. multi-symbol-price-provider/requirements.md` |
| `abea47e28fb16799ff35b89f41e779664b6a33b64a831a85302bd81e7ae675dd` | `spec/archive/t-25. multi-symbol-price-provider/final-verification.md` |
| `d3b6236dea78577a9cf61cb7de5317cd5e4e0cf5fa2f9f1fe495c25a22ba39a2` | `spec/archive/t-29. provider-backpressure/proposal.md` |
| `611117702cde164adec875edba501e4a5e7d484d36d1a3e8aa9f13b93b15064a5` | `spec/backlog/t-49. finam-grpc-reconnect-ownership/proposal.md` |

## Внешний модуль

`github.com/Ruvad39/go-finam-grpc v0.8.1`, закреплён `go.mod`/`go.sum`.
Изученные файлы сохранены рядом в `external/go-finam-grpc-v0.8.1/`:

| SHA-256 | Файл |
|---|---|
| `fbc68ddf2d59831248450dd44a1725b4b93d1fd8f3348324fd19bb6447c38042` | `bar_stream.go` |
| `943757972dee647016daefffbe3cec7fb60136aa173a375103d0809c99599fb9` | `client.go` |
| `6697df860f6cce12fa9f29a79f277b12bf79c3bc91e1ad876b3b95b4dcfbc23a` | `errors.go` |
| `9acce6389044afb0a19e30c598ed4f2fae4a3b9ff3d93b2e30b08efa3a7af0ae` | `options.go` |
| `12ed24bf5b2af9f3603ec380a84bd49f5d0d4ef84cfc1b8df5baac47ab15de4f` | `token.go` |
| `77e5d88ce4e852b8628f0b2db949c8eb28457c69dbbd1b19d5fa89388987149b` | `account_stream.go` |
| `66316c695132321a3863ffeac6c4735a6c6e6b43c09705814b94c8641b2963eb` | `order_stream.go` |
| `5668d692b52d91d7363094e8a655e2ffc79daa3ac9c643411a48ef60aadfc08f` | `trade_stream.go` |

Этот manifest фиксирует доступность входов, а не завершение их анализа и не PASS `VAL-DOMAIN-TRANSPORT`.

## Дополнительные входы при продолжении

Исторические AC/CON и завершённость, будущая T-41 и достижимые consumers; каждый файл сверен с B.

| SHA-256 | Путь |
|---|---|
| `8e60e44a149697413de6a0998d8545165090c33492b99ab15d6415e94742a116` | `internal/trading_robot/order_management/order_placer.go` |
| `dece544d01e4308a5684f15e8c10eeea8a56f5cd469c779950923be607490604` | `internal/trading_robot/position/order_apply.go` |
| `2a59b494a488cab95e6f9e2cc5c7704f105d296df9ce7031390b08120c7d58a6` | `internal/trading_robot/supervisor/health.go` |
| `0f551cde950abba547733de0ec3599e9b2942c4746ff8eb2737b2c72e230337a` | `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go` |
| `28787b000952160b303cb8e8eebad9c78ab69198d20a152915418ffe21e4b6e2` | `cmd/trading_robot/main.go` |
| `856d1e2c29a9ed11354873240a15f97154c8cd227d03db382f95f613a1134160` | `internal/price/provider/latest_candles_provider.go` |
| `01c5393e7da5a2a86a54239c5289dde2dff1ca793f6317cf5b8795a975e86acf` | `spec/archive/t-24. multi-robot/acceptance_criteria.md` |
| `b116025a079aff921098afda2834eefa8fdabb1316a551593811e6d071674935` | `spec/archive/t-24. multi-robot/constraints.md` |
| `9543d130b9e0518ddd5cf00971b420ce3e037969dfafd49ee49ef983d26a2131` | `spec/archive/t-25. multi-symbol-price-provider/acceptance_criteria.md` |
| `2b2ee5ca954a5b29b4c911d83a96af3dc3451a8e2be7d55ffa15826ad60acbe2` | `spec/archive/t-25. multi-symbol-price-provider/constraints.md` |
| `de692b4da23b44bbe0fdf679089baee0c5f2f73df9b3f80786c05a9269bcc515` | `spec/archive/t-32. position-manager-refactoring/requirements.md` |
| `25b6c5d556a8fc1cc872a7e225a9360f4c4962a0533166b375c7a6ac53216a6f` | `spec/archive/t-32. position-manager-refactoring/acceptance_criteria.md` |
| `03b1ef07bd7c78bd5a990a3fb2e81f5dd54193c6379966aad60fe86ab914a79b` | `spec/archive/t-32. position-manager-refactoring/constraints.md` |
| `b6af50bc74cbd09b9f673bb8f09fe016e3b35edb7a54031f996eb0662babd1ee` | `spec/archive/t-32. position-manager-refactoring/final-verification.md` |
| `d8bc4a7fc75c5fcd4251dbf343ba22dbbe186cdcee4a5721fb96c070abef7a60` | `spec/archive/t-34. trade-stream-metrics/requirements.md` |
| `be0ddca8bdafea21648a8b99562d06b2eb23538865099d7aa4615df645f44ccd` | `spec/archive/t-34. trade-stream-metrics/acceptance_criteria.md` |
| `a13d942c94b8b793c6716aec5c786c5abb8df649b58ec5a0dfda5ba4646e7ed9` | `spec/archive/t-34. trade-stream-metrics/constraints.md` |
| `282c6c6b461cfaea89a459857dce33515205a5db210c3dc43f6fbce3ad8f9f41` | `spec/archive/t-34. trade-stream-metrics/final-verification.md` |
| `9b1e684371f6866c4d9b5bb3aab7f7aa240b61d9f33607d45b20f1d8d4dfe8a1` | `spec/archive/t-35. account-streaming/requirements.md` |
| `54043484159ae0510c43efb4982be28debf0745c1f1a712f3f62d4a9f069d04f` | `spec/archive/t-35. account-streaming/acceptance_criteria.md` |
| `f123ae6a63dea13ebe26a384a26a9b9608fe240045edf9d72abb0946ad101293` | `spec/archive/t-35. account-streaming/constraints.md` |
| `5c1de8c34b4fc095235c9701a6cdcfafb123365b330cddc69ebc53c10487f9b5` | `spec/archive/t-35. account-streaming/final-verification.md` |
| `968ea20f9e27819de5bd0a2c54f3609f94d9dd6de98c8fd02e6059bfe69fd4ae` | `spec/t-41. price-stream-staleness-closing/requirements.md` |
| `5abed17002f4cfc67ce277838d05f07fbd3c96dc0ee43a88e340676f09e53f97` | `spec/t-41. price-stream-staleness-closing/acceptance_criteria.md` |
| `b9fcb268e2f6ae0957f36f0bf91e9f4c2b2802ccfdb3490882bcdebb8da4bd93` | `spec/t-41. price-stream-staleness-closing/constraints.md` |
| `7c73d391923173235b882decbb8a17ea9b7d11a5a3c404169504e19a1cf7e84f` | `spec/t-41. price-stream-staleness-closing/task.md` |
| `f8c52c9de4d51c9373728dba0b156af04ccd71c34d7104f2b9250d2a013cb0ea` | `spec/t-41. price-stream-staleness-closing/integration-contract-t50.md` |
