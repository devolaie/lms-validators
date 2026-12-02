package main

import (
	"github.com/devolaie/validators/service-cpu/sim"
	"github.com/devolaie/validators/validator"
)

func main() {
	validator.Serve(sim.Run)
}
