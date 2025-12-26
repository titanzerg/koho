package main

import (
	"flag"

	"koho/internal/app"
)

func main() {
	waitSeconds := flag.Int("wait", 0, "seconds to wait between start and stop")
	startOnly := flag.Bool("start-only", false, "only call start_working")
	stopOnly := flag.Bool("stop-only", false, "only call stop_working")
	envPath := flag.String("env", ".env", "path to .env file")
	debug := flag.Bool("debug", false, "print request details (cookies redacted)")
	dayArg := flag.String("i", "", "day or day range to process (e.g. 16 or 22-25)")
	inputPath := flag.String("input", "input.csv", "path to input CSV")
	flag.Parse()

	app.Run(app.Options{
		WaitSeconds: *waitSeconds,
		StartOnly:   *startOnly,
		StopOnly:    *stopOnly,
		EnvPath:     *envPath,
		Debug:       *debug,
		DayArg:      *dayArg,
		InputPath:   *inputPath,
	})
}
