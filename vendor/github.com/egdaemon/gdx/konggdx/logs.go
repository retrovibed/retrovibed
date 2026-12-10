package konggdx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/exp/trace"
)

// read loads from trace file
type Logs struct {
	Path string `arg:"" name:"path" help:"path to trace file or stdin"`
}

func (t Logs) Run(ctx context.Context) error {
	var src io.Reader = os.Stdin
	if len(t.Path) > 0 && t.Path != "-" {
		f, err := os.Open(t.Path)
		if err != nil {
			return err
		}
		defer f.Close()
		src = f
	}

	return t.run(ctx, src, os.Stdout)
}

func (t Logs) run(ctx context.Context, src io.Reader, out io.Writer) error {
	r, err := trace.NewReader(src)
	if err != nil {
		return err
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		ev, err := r.ReadEvent()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}

		if ev.Kind() == trace.EventLog {
			l := ev.Log()
			if _, err := fmt.Fprintf(out, "%d [%s] %s\n", ev.Time(), l.Category, l.Message); err != nil {
				return err
			}
		}
	}
}
