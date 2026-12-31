package cmdmedia

import (
	"bytes"
	"context"
	"io"
	"os"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/library"
	"github.com/retrovibed/retrovibed/shallows/media"
)

// knownquery runs the media identification model against each query read from stdin and
// writes the model's output, confidence and garbled values to stdout as jsonl.
type knownquery struct{}

func (t knownquery) Run(gctx *cmdopts.Global, stdout cmdopts.Stdout) (err error) {
	var in io.Reader = bytes.NewReader(nil)
	if cmdopts.Readable(os.Stdin) {
		in = os.Stdin
	}

	return t.run(gctx.Context, in, stdout, library.NewQueryerCleanerAuto())
}

func (t knownquery) run(ctx context.Context, in io.Reader, out io.Writer, cleaner library.QueryCleaner) (err error) {
	type result struct {
		Input      string  `json:"input"`
		Output     string  `json:"output"`
		Confidence float32 `json:"confidence"`
		Garbled    float32 `json:"garbled"`
		Error      string  `json:"error,omitempty"`
	}

	var count uint

	enc := jsonl.NewEncoder(out)
	seq := jsonl.Iter[*media.KnownMatchRequest](jsonl.NewDecoder(in))
	for rec := range seq.Each(ctx) {
		count++

		res := result{Input: rec.Query}
		var cerr error
		res.Output, res.Confidence, res.Garbled, cerr = cleaner.Clean(ctx, stringsx.CompactWhitespace(rec.Query))
		if cerr != nil {
			res.Error = cerr.Error()
		}

		if err = enc.Encode(res); err != nil {
			return errorsx.Wrap(err, "unable to write result")
		}
	}

	if err = seq.Err(); err != nil {
		return errorsx.Wrap(err, "failed to decode input")
	}

	if count == 0 {
		return errorsx.New("query is required: stdin was empty")
	}

	return nil
}
