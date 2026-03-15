// cmd/preview.go
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/github-activity/internal/grid"
	"github.com/user/github-activity/internal/preview"
)

var previewCmd = &cobra.Command{
	Use:   "preview [message]",
	Short: "Preview how a message will look on the contribution graph without generating commits",
	Args:  cobra.ExactArgs(1),
	RunE:  runPreview,
}

func init() {
	rootCmd.AddCommand(previewCmd)
}

func runPreview(cmd *cobra.Command, args []string) error {
	message := args[0]
	year, _ := cmd.Flags().GetInt("year")
	alignStr, _ := cmd.Flags().GetString("align")
	padding, _ := cmd.Flags().GetInt("padding")
	overflowStr, _ := cmd.Flags().GetString("overflow")

	align, err := grid.ParseAlignment(alignStr)
	if err != nil {
		return err
	}
	overflow, err := grid.ParseOverflow(overflowStr)
	if err != nil {
		return err
	}

	g, err := grid.RenderMessage(message, grid.RenderOptions{
		Align:    align,
		Padding:  padding,
		Overflow: overflow,
	})
	if err != nil {
		return fmt.Errorf("rendering message: %w", err)
	}

	fmt.Print(preview.RenderASCIIWithHeader(g, message, year))
	return nil
}
