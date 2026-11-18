package dependenci_injection

import (
	"fmt"
	"io"
	"log/slog"
)

func Greet(writer io.Writer, name string) error {
	if _, err := fmt.Fprintf(writer, "Hello, %s", name); err != nil {
		return fmt.Errorf("greetings %s :%w", name, err)
	}
	return nil
	slog.Any()
}
