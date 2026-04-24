package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/saaramrani/things-go/internal/config"
	"github.com/saaramrani/things-go/internal/writer"
)

var addJSONCmd = &cobra.Command{
	Use:   "add-json",
	Short: "Bulk create/update items from a Things JSON payload",
	Long: `Invokes things:///add-json with a payload that describes a full tree of
projects, headings, to-dos, and checklist items. Supports both create (default)
and update operations (operation: "update", id: "<uuid>").

Payload must be a JSON array of containers — see Cultured Code's
ThingsJSONCoder for the schema. Read from --file, --json, or stdin.`,
	RunE: runAddJSON,
}

var addJSONOpts struct {
	file     string
	json     string
	reveal   bool
	xSuccess string
	xError   string
	xSource  string
}

func init() {
	addJSONCmd.Flags().StringVar(&addJSONOpts.file, "file", "", "path to a JSON file with the payload ('-' for stdin)")
	addJSONCmd.Flags().StringVar(&addJSONOpts.json, "json", "", "inline JSON payload")
	addJSONCmd.Flags().BoolVar(&addJSONOpts.reveal, "reveal", false, "navigate to the first created item")
	addJSONCmd.Flags().StringVar(&addJSONOpts.xSuccess, "x-success", "", "x-callback-url on success")
	addJSONCmd.Flags().StringVar(&addJSONOpts.xError, "x-error", "", "x-callback-url on error")
	addJSONCmd.Flags().StringVar(&addJSONOpts.xSource, "x-source", "", "x-callback-url source app name")
	rootCmd.AddCommand(addJSONCmd)
}

func runAddJSON(cmd *cobra.Command, args []string) error {
	payload, err := readAddJSONPayload(cmd)
	if err != nil {
		return err
	}

	// Parse to validate shape and detect update operations.
	var items []map[string]interface{}
	if err := json.Unmarshal([]byte(payload), &items); err != nil {
		return fmt.Errorf("invalid JSON payload: %w", err)
	}

	needsAuth := anyUpdateOperation(items)

	opts := writer.AddJSONOpts{
		Data:     payload,
		Reveal:   addJSONOpts.reveal,
		XSuccess: addJSONOpts.xSuccess,
		XError:   addJSONOpts.xError,
		XSource:  addJSONOpts.xSource,
	}

	if needsAuth {
		cfg, err := config.LoadFrom(configPath)
		if err != nil || cfg.AuthToken == "" {
			return ErrConfig("auth-token required for update operations. Run: things config set auth-token <token>")
		}
		opts.AuthToken = cfg.AuthToken
	}

	if err := thingsWriter.AddJSON(opts); err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), `{"status":"ok"}`)
	return nil
}

func readAddJSONPayload(cmd *cobra.Command) (string, error) {
	if addJSONOpts.json != "" && addJSONOpts.file != "" {
		return "", fmt.Errorf("--json and --file are mutually exclusive")
	}
	if addJSONOpts.json != "" {
		return addJSONOpts.json, nil
	}
	if addJSONOpts.file == "" {
		return "", fmt.Errorf("one of --file or --json is required (use --file - for stdin)")
	}
	if addJSONOpts.file == "-" {
		b, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return "", fmt.Errorf("reading stdin: %w", err)
		}
		return string(b), nil
	}
	b, err := os.ReadFile(addJSONOpts.file)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", addJSONOpts.file, err)
	}
	return string(b), nil
}

// anyUpdateOperation walks the payload looking for operation:"update" anywhere.
func anyUpdateOperation(items []map[string]interface{}) bool {
	for _, it := range items {
		if hasUpdate(it) {
			return true
		}
	}
	return false
}

func hasUpdate(m map[string]interface{}) bool {
	if op, ok := m["operation"].(string); ok && op == "update" {
		return true
	}
	// Recurse into attributes.items (the standard Things JSON container shape).
	if attrs, ok := m["attributes"].(map[string]interface{}); ok {
		if items, ok := attrs["items"].([]interface{}); ok {
			for _, item := range items {
				if child, ok := item.(map[string]interface{}); ok && hasUpdate(child) {
					return true
				}
			}
		}
	}
	// Also look at a top-level "items" for leniency.
	if items, ok := m["items"].([]interface{}); ok {
		for _, item := range items {
			if child, ok := item.(map[string]interface{}); ok && hasUpdate(child) {
				return true
			}
		}
	}
	return false
}
