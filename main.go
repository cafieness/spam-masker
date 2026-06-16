package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"spammasker/service"
	"syscall"

	"github.com/urfave/cli/v2"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	app := &cli.App{
		Name:  "Spam Masker",
		Usage: "For masking spam links",
		Action: func(c *cli.Context) error {
			inputPath := c.String("input")
			outputPath := c.String("output")

			levelStr := c.String("level")

			var level slog.Level
			switch levelStr {
			case "debug":
				level = slog.LevelDebug
			case "info":
				level = slog.LevelInfo
			case "warn":
				level = slog.LevelWarn
			case "error":
				level = slog.LevelError
			default:
				return fmt.Errorf("unknown level log: %s", levelStr)
			}

			logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
				Level: level,
			}))

			prod := &service.FileProducer{
				Path: inputPath,
			}
			pres := &service.FilePresenter{
				Path: outputPath,
			}
			service := service.NewService(prod, pres, logger)

			err := service.Run(ctx)
			if err != nil {
				fmt.Println(err)
			}
			return nil
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "input",
				Aliases:  []string{"i"},
				Usage:    "path to your example",
				Required: true,
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "output",
				Value:   "output.txt",
			},
			&cli.StringFlag{
				Name:    "level",
				Aliases: []string{"l"},
				Usage:   "log-level",
				Value:   "debug",
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Println("shutting down...")
		log.Fatal(err)
	}
	fmt.Println("shutting down...")

}
