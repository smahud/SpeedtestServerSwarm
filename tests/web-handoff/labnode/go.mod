// Separate module on purpose: the lab needs net/http's HTTP2Config (Go 1.24+)
// while the product and its CI stay on Go 1.23. "go build ./..." and
// "go vet ./..." at the repository root do not include it.
module github.com/smahud/SpeedtestServerSwarm/tests/web-handoff/labnode

go 1.24

require github.com/smahud/SpeedtestServerSwarm v0.0.0

replace github.com/smahud/SpeedtestServerSwarm => ../../..
