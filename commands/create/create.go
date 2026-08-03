package create

import (
	"fmt"
	"strings"

	"github.com/ncobase/cli/commands/internal/generation"
	"github.com/ncobase/cli/generator"
	"github.com/spf13/cobra"
)

var knownTypes = map[string]string{
	"core":     "core",
	"biz":      "biz",
	"business": "business",
	"plugin":   "plugin",
}

func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "create [extension type or name] [name|.]",
		Aliases: []string{"gen", "generate"},
		Short:   "Create new extension components",
		Long: `Create new extensions within an existing ncobase project.

Examples:
  nco create
  nco create . --yes
  nco create core auth
  nco create core . --yes
  nco create biz crm
  nco create plugin payment`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 2 {
				return fmt.Errorf("create accepts an extension name or type and name")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				if _, ok := knownTypes[strings.ToLower(args[0])]; ok {
					return cmd.Help()
				}
			}

			opts := generator.DefaultOptions()
			inferred := len(args) == 0
			var err error
			switch len(args) {
			case 0:
				opts.Type = "direct"
				opts.Name, err = generation.DirectoryName()
			case 1:
				opts.Type = "direct"
				if generation.IsPathArgument(args[0]) {
					opts.Name, err = generation.PathName(args[0])
					inferred = true
				} else {
					opts.Name = args[0]
				}
			default:
				opts.Type = resolveType(args[0])
				if opts.Type == "custom" {
					opts.CustomDir = args[0]
				}
				if generation.IsPathArgument(args[1]) {
					opts.Name, err = generation.PathName(args[1])
					inferred = true
				} else {
					opts.Name = args[1]
				}
			}
			if err != nil {
				return err
			}

			output, err := generation.ReadFlags(cmd, opts, generation.FlagConfig{Path: true, WithCmd: true, Group: true})
			if err != nil {
				return err
			}
			confirmed, err := generation.Confirmed(cmd)
			if err != nil {
				return err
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

	cmd.AddCommand(newTypedCommand("core", []string{"c"}, "Create a new extension in core domain"))
	cmd.AddCommand(newTypedCommand("biz", nil, "Create a new extension in business domain"))
	cmd.AddCommand(newTypedCommand("business", []string{"b"}, "Create a new extension in business domain"))
	cmd.AddCommand(newTypedCommand("plugin", []string{"p"}, "Create a new extension in plugin domain"))

	generation.AddFlags(cmd, generation.FlagConfig{Path: true, WithCmd: true, Group: true})

	return cmd
}

func newTypedCommand(extType string, aliases []string, short string) *cobra.Command {
	cmd := &cobra.Command{
		Use:     extType + " [name|.]",
		Aliases: aliases,
		Short:   short,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 1 {
				return fmt.Errorf("%s requires one extension name", extType)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := generator.DefaultOptions()
			opts.Type = extType
			inferred := len(args) == 0
			var err error
			if len(args) == 0 {
				opts.Name, err = generation.DirectoryName()
			} else if generation.IsPathArgument(args[0]) {
				opts.Name, err = generation.PathName(args[0])
				inferred = true
			} else {
				opts.Name = args[0]
			}
			if err != nil {
				return err
			}

			output, err := generation.ReadFlags(cmd, opts, generation.FlagConfig{Path: true, WithCmd: true, Group: true})
			if err != nil {
				return err
			}
			confirmed, err := generation.Confirmed(cmd)
			if err != nil {
				return err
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

	generation.AddFlags(cmd, generation.FlagConfig{Path: true, WithCmd: true, Group: true})
	return cmd
}

func resolveType(value string) string {
	if extType, ok := knownTypes[strings.ToLower(value)]; ok {
		return extType
	}
	return "custom"
}
