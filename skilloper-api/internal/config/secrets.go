package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// readSecret reads name from the environment, or from the file at name_FILE without one trailing newline.
// Errors name the variable and path, never the contents.
func readSecret(name string) (string, error) {
	fileVar := name + "_FILE"
	value, path := os.Getenv(name), os.Getenv(fileVar)
	switch {
	case value != "" && path != "":
		return "", fmt.Errorf("both %s and %s are set; use only one", name, fileVar)
	case path == "":
		return value, nil
	}
	content, err := os.ReadFile(path) //nolint:gosec // the Operator chooses the path
	if err != nil {
		var pathErr *fs.PathError
		if errors.As(err, &pathErr) {
			err = pathErr.Err
		}
		return "", fmt.Errorf("cannot read %s at %s: %w", fileVar, path, err)
	}
	secret := string(content)
	if trimmed, ok := strings.CutSuffix(secret, "\r\n"); ok {
		secret = trimmed
	} else {
		secret = strings.TrimSuffix(secret, "\n")
	}
	if secret == "" {
		return "", fmt.Errorf("%s at %s is empty", fileVar, path)
	}
	return secret, nil
}
