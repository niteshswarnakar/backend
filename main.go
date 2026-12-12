package main

import (
	_ "embed"

	"github.com/niteshswarnakar/ticket_booking_system/cmd"
)

//go:embed openapi.json
var OpenAPISpec []byte

func main() {
	cmd.Run(OpenAPISpec)
}
