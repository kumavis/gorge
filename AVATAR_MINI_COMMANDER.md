# Avatar Mini Commander experiments

This branch starts at Gorge commit `28d54c578e2addac839f9cc5b159087290a9160e`. It adds the two-seat Avatar Mini Commander rules, an explicit starting seat, the optional Avatar and Katara policies, and their regression fixtures.

Build the simulator using the upstream Go toolchain.

```sh
go build -o mtgsim ./cmd/mtgsim
./mtgsim -h
```

The `-avatar-mini` flag selects the 40-card house format. It uses 20 starting life, one commander per deck, London mulligans and disabled commander damage losses. Provide the full Forge card and token corpus with `-dir`. Add `-first-seat` or a schedule to control who plays first. The optional Katara postcombat policy can be assigned to an individual seat. Upstream modes and their default policies are available as before.

The upstream Apache 2.0 license applies.
