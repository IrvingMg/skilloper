// Package cli holds the server binary's subcommands.
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"go.uber.org/zap"

	"github.com/irvingmg/skilloper/skilloper-api/internal/config"
	"github.com/irvingmg/skilloper/skilloper-api/internal/database"
	"github.com/irvingmg/skilloper/skilloper-api/internal/services"
)

var ErrPasswordsDiffer = errors.New("the two passwords differ")

// ResetPassword sets a new password for username, read from in: asked twice when in is a terminal,
// otherwise one line. It opens the database without migrations or Admin bootstrap.
func ResetPassword(dbConfig config.DatabaseConfig, username string, in io.Reader, out io.Writer, terminal bool) error {
	reader := bufio.NewReader(in)
	password, err := readPassword(reader, out, terminal, "New password: ")
	if err != nil {
		return err
	}
	if terminal {
		again, err := readPassword(reader, out, terminal, "Repeat new password: ")
		if err != nil {
			return err
		}
		if again != password {
			return ErrPasswordsDiffer
		}
	}

	if dbConfig.DBDriver == config.DBDriverSQLite {
		if _, err := os.Stat(dbConfig.DatabasePath); err != nil {
			return fmt.Errorf("no database at DATABASE_PATH %s: %w", dbConfig.DatabasePath, err)
		}
	}
	db, err := database.Open(&dbConfig, zap.NewNop())
	if err != nil {
		return err
	}
	if sqlDB, err := db.DB(); err == nil {
		defer func() { _ = sqlDB.Close() }()
	}

	stored, err := services.ResetPassword(db, username, password)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "Password reset for %s; their sessions have ended.\n", stored)
	return nil
}

func readPassword(reader *bufio.Reader, out io.Writer, terminal bool, prompt string) (string, error) {
	if terminal {
		_, _ = fmt.Fprint(out, prompt)
	}
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("reading the password: %w", err)
	}
	if terminal {
		_, _ = fmt.Fprintln(out)
	}
	line = strings.TrimSuffix(line, "\n")
	return strings.TrimSuffix(line, "\r"), nil
}
