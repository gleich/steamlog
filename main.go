package main

import (
	"time"

	"go.mattglei.ch/steamlog/internal/config"
	"go.mattglei.ch/timber"
)

func main() {
	timber.Timezone(time.Local)
	timber.Info("hello world")

	conf, err := config.Read()
	if err != nil {
		timber.Fatal(err, "failed to read configuration file")
	}
	timber.Debug(conf.DeviceName)
}
