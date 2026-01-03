package main

import (
	"log"

	"github.com/kiemlicz/nos/internal/common"
)

var Version = "dev"

func main() {
	config, err := common.SetupConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
		return
	}
	common.SetupLog(config.Log.Level)
	common.Log.Debugf("NOS: %s, Config: %+v", Version, config)

}
