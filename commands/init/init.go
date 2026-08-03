package initcmd

import (
	"fmt"
	"strings"

	"github.com/ncobase/cli/commands/internal/generation"
	"github.com/ncobase/cli/generator"
	"github.com/spf13/cobra"
)

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init [name|path]",
		Short: "Initialize a new ncore application",
		Long: `Initialize a new ncore application with complete project structure.

Examples:
  nco init myapp
  nco init
  nco init . --yes
  nco init ./services/myapp --yes
  nco init myapp --type modular --db postgres --use-redis --use-meilisearch
  nco init myapp --path ./apps --use-ent --db postgres
  nco init myapp --use-redis --use-kafka`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return fmt.Errorf("init requires one application name")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := generator.DefaultOptions()
			opts.Type = "direct"
			opts.Standalone = true
			opts.WithCmd = true

			output, err := generation.ReadFlags(cmd, opts, generation.FlagConfig{Path: true, Type: true})
			if err != nil {
				return err
			}
			confirmed, err := generation.Confirmed(cmd)
			if err != nil {
				return err
			}

			inferred := len(args) == 0
			switch {
			case len(args) == 0:
				opts.InPlace = true
				if opts.OutputPath == "" {
					opts.OutputPath = "."
				}
				opts.Name, err = generation.PathName(opts.OutputPath)
				if err != nil {
					return err
				}
			case generation.IsPathArgument(args[0]):
				if opts.OutputPath != "" {
					return fmt.Errorf("init target path %q cannot be combined with --path; use either the positional path or --path", args[0])
				}
				opts.InPlace = true
				opts.OutputPath = args[0]
				opts.Name, err = generation.PathName(args[0])
				if err != nil {
					return err
				}
				inferred = true
			default:
				opts.Name = strings.TrimSpace(args[0])
			}

			if inferred && !opts.DryRun && !confirmed {
				opts.Name, err = generation.ConfirmName(cmd, opts.Name, opts.OutputPath)
				if err != nil {
					return err
				}
			}

			result, err := generator.Generate(opts)
			if err != nil {
				return err
			}
			return generation.WriteResult(cmd, result, output)
		},
	}

	generation.AddFlags(cmd, generation.FlagConfig{Path: true, Type: true})

	return cmd
}
