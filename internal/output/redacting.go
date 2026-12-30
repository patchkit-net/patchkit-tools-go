package output

import (
	"errors"
	"fmt"

	"github.com/patchkit-net/patchkit-tools-go/internal/redact"
)

// redactingOutput hides secrets in messages before passing them on.
// Result is left alone: commands decide what their own data contains.
type redactingOutput struct {
	Outputter
}

func (r redactingOutput) Info(msg string) {
	r.Outputter.Info(redact.String(msg))
}

func (r redactingOutput) Infof(format string, args ...interface{}) {
	r.Info(fmt.Sprintf(format, args...))
}

func (r redactingOutput) Warn(msg string) {
	r.Outputter.Warn(redact.String(msg))
}

func (r redactingOutput) Warnf(format string, args ...interface{}) {
	r.Warn(fmt.Sprintf(format, args...))
}

func (r redactingOutput) Error(err error, suggestion string) {
	r.Outputter.Error(errors.New(redact.String(err.Error())), redact.String(suggestion))
}

func (r redactingOutput) UpdateProgressMessage(msg string) {
	r.Outputter.UpdateProgressMessage(redact.String(msg))
}
