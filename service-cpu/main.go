package main

import (
	"github.com/devolaie/lms-validators/service-cpu/sim"
	"github.com/devolaie/lms-validators/validator"
)

func main() {
	validator.Serve(sim.Run)
}
