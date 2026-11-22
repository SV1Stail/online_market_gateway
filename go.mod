module github.com/SV1Stail/online_market_gateway

go 1.27.2

require (
	github.com/SV1Stail/online_market v0.0.0
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.32.0
	github.com/stretchr/testify v1.12.1
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261019180522-ce908d29299b
	google.golang.org/grpc v1.85.0
	google.golang.org/protobuf v1.36.12
)

require (
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/net v0.62.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261019180522-ce908d29299b // indirect
)

// Local development and Docker builds consume contracts from the sibling
// online_market repository. Published builds should replace this with a
// tagged online_market module version that contains the generated stubs.
replace github.com/SV1Stail/online_market => ../online_market/backend
