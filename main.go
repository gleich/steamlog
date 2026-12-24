package main

import (
	"context"
	"time"

	"go.mattglei.ch/steamlog/internal/config"
	"go.mattglei.ch/steamlog/internal/steam"
	"go.mattglei.ch/steamlog/internal/system"
	"go.mattglei.ch/timber"
)

func main() {
	timber.Timezone(time.Local)
	timber.TimeFormat("Jan 2 3:04:05pm")
	timber.Done("booted")

	_, err := config.Read()
	if err != nil {
		timber.Fatal(err, "failed to read configuration file")
	}

	device, err := system.Load()
	if err != nil {
		timber.Fatal(err, "failed to load system information")
	}
	timber.Debugf("%#v", device)

	err = steam.Watch(context.Background(), func() {
		timber.Info("game launched")
	})
	if err != nil {
		timber.Fatal(err, "failed to watch for game launches")
	}
}
