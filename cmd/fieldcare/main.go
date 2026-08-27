package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/1260124186-cc/fieldcare-orchestrator/internal/service"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: fieldcare <register|schedule|complete|report|demo>")
		os.Exit(2)
	}
	app := service.NewCoordinator()
	command := os.Args[1]
	var err error
	switch command {
	case "register":
		flags := flag.NewFlagSet(command, flag.ExitOnError)
		asset := flags.String("asset", "air-handler-7", "asset")
		severity := flags.String("severity", "normal", "severity")
		flags.Parse(os.Args[2:])
		_, err = app.Register(*asset, *severity)
		if err == nil {
			fmt.Println("registered", *asset)
		}
	case "schedule":
		flags := flag.NewFlagSet(command, flag.ExitOnError)
		asset := flags.String("asset", "air-handler-7", "asset")
		window := flags.String("window", "morning", "window")
		flags.Parse(os.Args[2:])
		_, err = app.Register(*asset, "high")
		if err == nil {
			_, err = app.Schedule(*asset, *window)
		}
		if err == nil {
			fmt.Println("scheduled", *asset, *window)
		}
	case "complete":
		flags := flag.NewFlagSet(command, flag.ExitOnError)
		asset := flags.String("asset", "air-handler-7", "asset")
		note := flags.String("note", "inspected", "note")
		flags.Parse(os.Args[2:])
		_, err = app.Register(*asset, "high")
		if err == nil {
			_, err = app.Schedule(*asset, "morning")
		}
		if err == nil {
			_, err = app.Complete(*asset, *note)
		}
		if err == nil {
			fmt.Println("completed", *asset)
		}
	case "report":
		_, err = app.Register("air-handler-7", "high")
		if err == nil {
			_, err = app.Schedule("air-handler-7", "morning")
		}
		if err == nil {
			fmt.Println(app.Report())
		}
	case "demo":
		_, err = app.Register("air-handler-7", "high")
		if err == nil {
			_, err = app.Schedule("air-handler-7", "morning")
		}
		if err == nil {
			_, err = app.Complete("air-handler-7", "inspected airflow")
		}
		if err == nil {
			fmt.Println(app.Report())
		}
	default:
		err = fmt.Errorf("unknown command %q", command)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
