module github.com/hisshihi/microservices-course/payment

go 1.27.5

replace github.com/hisshihi/microservices-course/shared => ../shared

require (
	github.com/hisshihi/microservices-course/shared v0.0.0-00010101000000-000000000000
	google.golang.org/grpc v1.86.0
)

require (
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260921155816-b14227669459 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)
