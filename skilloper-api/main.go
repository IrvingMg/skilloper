package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"golang.org/x/term"

	"github.com/irvingmg/skilloper/skilloper-api/internal/cli"
	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	"github.com/irvingmg/skilloper/skilloper-api/internal/database"
	"github.com/irvingmg/skilloper/skilloper-api/internal/logger"
	"github.com/irvingmg/skilloper/skilloper-api/internal/server"
)

const usage = "usage: skilloper-api [reset-password <username>]"

func main() {
	if len(os.Args) > 1 {
		os.Exit(runCommand(os.Args[1:]))
	}
	serve()
}

func runCommand(args []string) int {
	if args[0] != "reset-password" || len(args) != 2 {
		fmt.Fprintln(os.Stderr, usage)
		return 1
	}
	dbConfig, err := config.LoadDatabase()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}
	fd := int(os.Stdin.Fd())
	terminal := term.IsTerminal(fd)
	var in io.Reader = os.Stdin
	if terminal {
		in = noEchoReader{fd: fd}
	}
	if err := cli.ResetPassword(*dbConfig, args[1], in, os.Stdout, terminal); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}
	return 0
}

// noEchoReader reads one line per Read from the terminal with echo off.
type noEchoReader struct{ fd int }

func (r noEchoReader) Read(p []byte) (int, error) {
	line, err := term.ReadPassword(r.fd)
	if err != nil {
		return 0, err
	}
	return copy(p, append(line, '\n')), nil
}

func serve() {
	log, err := logger.NewFromEnv()
	if err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	defer log.Sync()

	cfg := config.Load()
	log.Info("Configuration loaded",
		zap.String("port", cfg.Port),
		zap.String("database_path", cfg.DatabasePath),
	)

	db, err := database.New(cfg, log)
	if err != nil {
		log.Fatal("Failed to initialize database", zap.Error(err))
	}

	srv := server.New(cfg, db, log)
	srv.SetStaticFS(StaticFiles)
	if err := srv.Initialize(); err != nil {
		log.Fatal("Failed to initialize server", zap.Error(err))
	}

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		srv.Shutdown()
	}()

	log.Info("Starting server")
	if err := srv.Start(); err != nil {
		log.Fatal("Failed to start server", zap.Error(err))
	}
}
