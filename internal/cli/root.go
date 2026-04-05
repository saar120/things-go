package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:           "things",
	Short:         "A CLI for Things 3",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		code := classifyError(err)
		fmt.Fprintf(os.Stderr, `{"error":%s}`+"\n", mustQuote(err.Error()))
		os.Exit(code)
	}
}

func classifyError(err error) int {
	if ae, ok := err.(*AppError); ok {
		return ae.Code
	}
	return 1
}

// AppError wraps errors with an exit code for structured error output.
type AppError struct {
	Msg  string
	Code int
}

func (e *AppError) Error() string { return e.Msg }

func ErrThings(msg string) error { return &AppError{Msg: msg, Code: 2} }
func ErrConfig(msg string) error { return &AppError{Msg: msg, Code: 3} }

func mustQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func printJSON(cmd *cobra.Command, v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	cmd.Println(string(data))
	return nil
}
