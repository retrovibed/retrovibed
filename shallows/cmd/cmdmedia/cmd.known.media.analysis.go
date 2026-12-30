package cmdmedia

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdopts"
	"github.com/retrovibed/retrovibed/shallows/internal/jsonl"
	"github.com/retrovibed/retrovibed/shallows/library"
)

// knownanalysis aggregates the jsonl written by `media known query` and writes a single
// json summary to stdout.
type knownanalysis struct{}

func (t knownanalysis) Run(gctx *cmdopts.Global, stdout cmdopts.Stdout) (err error) {
	var in io.Reader = bytes.NewReader(nil)
	if cmdopts.Readable(os.Stdin) {
		in = os.Stdin
	}

	return t.run(gctx.Context, in, stdout)
}

func (t knownanalysis) run(ctx context.Context, in io.Reader, out io.Writer) (err error) {
	type row struct {
		Input      string  `json:"input"`
		Output     string  `json:"output"`
		Confidence float32 `json:"confidence"`
		Garbled    float32 `json:"garbled"`
		Error      string  `json:"error,omitempty"`
	}

	type summary struct {
		Total       uint64 `json:"total"`
		Errors      uint64 `json:"errors"`
		Blank       uint64 `json:"blank"`
		CopyThrough uint64 `json:"copy_through"`
		Multiline   uint64 `json:"multiline"`
		WithEpisode uint64 `json:"with_episode"`
		WithRelease uint64 `json:"with_release"`
		Confidence  struct {
			Average   float64 `json:"average"`
			Below50   uint64  `json:"below_50"`
			Below80   uint64  `json:"below_80"`
			AtLeast90 uint64  `json:"at_least_90"`
		} `json:"confidence"`
		Garbled struct {
			Average   float64 `json:"average"`
			AtLeast50 uint64  `json:"at_least_50"`
		} `json:"garbled"`
		// confident rows the model suspects are garbled.
		ConfidentGarbled uint64 `json:"confident_garbled"`
	}

	var (
		s                      summary
		scored                 uint64
		confidenceSum, garbSum float64
	)

	seq := jsonl.Iter[row](jsonl.NewDecoder(in))
	for r := range seq.Each(ctx) {
		s.Total++

		if r.Error != "" {
			s.Errors++
			continue
		}

		if strings.TrimSpace(r.Output) == "" {
			s.Blank++
		}

		if r.Output == r.Input {
			s.CopyThrough++
		}

		if strings.Contains(r.Output, "\n") {
			s.Multiline++
		}

		_, _, release, collation := library.ParseReleaseCollation(r.Output)
		if collation != "" {
			s.WithEpisode++
		}

		if release != "" {
			s.WithRelease++
		}

		// a negative confidence means the model does not report one.
		if r.Confidence < 0 {
			continue
		}

		scored++
		confidenceSum += float64(r.Confidence)
		garbSum += float64(r.Garbled)

		if r.Confidence < 0.5 {
			s.Confidence.Below50++
		}

		if r.Confidence < 0.8 {
			s.Confidence.Below80++
		}

		if r.Confidence >= 0.9 {
			s.Confidence.AtLeast90++
		}

		if r.Garbled >= 0.5 {
			s.Garbled.AtLeast50++
		}

		if r.Confidence >= 0.8 && r.Garbled >= 0.5 {
			s.ConfidentGarbled++
		}
	}

	if err = seq.Err(); err != nil {
		return errorsx.Wrap(err, "failed to decode input")
	}

	if s.Total == 0 {
		return errorsx.New("query results are required: stdin was empty")
	}

	if scored > 0 {
		s.Confidence.Average = confidenceSum / float64(scored)
		s.Garbled.Average = garbSum / float64(scored)
	}

	return errorsx.Wrap(jsonl.NewEncoder(out).Encode(s), "unable to write analysis")
}
