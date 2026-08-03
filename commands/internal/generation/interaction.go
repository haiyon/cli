package generation

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ncobase/cli/utils"
	"github.com/spf13/cobra"
)

// IsPathArgument reports whether a positional value is explicitly path-shaped.
func IsPathArgument(value string) bool {
	return value == "." || value == ".." || filepath.IsAbs(value) ||
		strings.HasPrefix(value, "."+string(os.PathSeparator)) || strings.ContainsAny(value, `/\\`)
}

// DirectoryName returns the current directory basename as a validated project name.
func DirectoryName() (string, error) {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current directory: %w", err)
	}

	name := filepath.Base(filepath.Clean(workingDirectory))
	if !utils.ValidateName(name) {
		return "", fmt.Errorf("current directory name %q is not a valid name; provide an explicit name", name)
	}
	return name, nil
}

// PathName returns the basename of a target path as a validated project name.
func PathName(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return DirectoryName()
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to resolve target path %q: %w", path, err)
	}
	name := filepath.Base(filepath.Clean(absolutePath))
	if !utils.ValidateName(name) {
		return "", fmt.Errorf("target directory name %q is not a valid name; provide an explicit name", name)
	}
	return name, nil
}

// ConfirmName accepts the inferred name, cancels the operation, or returns a custom name.
// Dry-run callers should skip this function because a dry run must never block on input.
func ConfirmName(cmd *cobra.Command, defaultName, targetDescription string) (string, error) {
	if strings.TrimSpace(targetDescription) == "" {
		targetDescription = "the current directory"
	}
	if !interactive(cmd.InOrStdin()) {
		return "", fmt.Errorf("confirmation is required for inferred target %q; rerun with --yes in a non-interactive environment", targetDescription)
	}

	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Use %q for %s? [Y/n/name]: ", defaultName, targetDescription); err != nil {
		return "", fmt.Errorf("failed to write confirmation prompt: %w", err)
	}

	reader := bufio.NewReader(cmd.InOrStdin())
	input, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("failed to read confirmation: %w", err)
	}
	input = strings.TrimSpace(input)
	if input == "" || strings.EqualFold(input, "y") || strings.EqualFold(input, "yes") {
		return defaultName, nil
	}
	if strings.EqualFold(input, "n") || strings.EqualFold(input, "no") {
		return "", fmt.Errorf("operation cancelled")
	}
	if !utils.ValidateName(input) {
		return "", fmt.Errorf("invalid name %q; use letters, numbers, hyphens, or underscores, and start with a letter", input)
	}
	return input, nil
}

func interactive(reader io.Reader) bool {
	file, ok := reader.(*os.File)
	if !ok {
		return true
	}
	if file.Name() == os.DevNull {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
