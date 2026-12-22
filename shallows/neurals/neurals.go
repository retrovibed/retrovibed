package neurals

import (
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
)

type Text struct {
	model     string
	seqLen    int
	numTokens int64
	pad       int64
	bos       int64
	eos       int64
	outputLen int
}

// TextOption is a slice of mutators enabling chaining:
//
//	NewText(TextOptions().Model("x").NumTokens(4096)...)
type TextOption []func(*Text)

func TextOptions() TextOption {
	return TextOption(nil)
}

func (t TextOption) SeqLen(n int) TextOption {
	return append(t, func(tt *Text) { tt.seqLen = n })
}

func (t TextOption) NumTokens(n int64) TextOption {
	return append(t, func(tt *Text) { tt.numTokens = n })
}

func (t TextOption) PAD(n int64) TextOption {
	return append(t, func(tt *Text) { tt.pad = n })
}

func (t TextOption) BOS(n int64) TextOption {
	return append(t, func(tt *Text) { tt.bos = n })
}

func (t TextOption) EOS(n int64) TextOption {
	return append(t, func(tt *Text) { tt.eos = n })
}

func (t TextOption) OutputLen(n int) TextOption {
	return append(t, func(tt *Text) { tt.outputLen = n })
}

func NewText(path string, options ...func(*Text)) *Text {
	return new(langx.Clone(Text{
		model:     path,
		seqLen:    256,
		numTokens: 4096,
		pad:       0,
		bos:       1,
		eos:       2,
		outputLen: 4096,
	}, options...))
}

// ConfidenceUnknown is reported when the model does not export a confidence output.
const ConfidenceUnknown float32 = -1

// Predict returns the output, the model's confidence in it as a fraction in [0, 1] (or
// ConfidenceUnknown when the model does not export one) and the model's garbled output
// (0.0 is clean, 1.0 is suspected garbled, 0.0 when the model does not export one).
func (t *Text) Predict(input string) (string, float32, float32, error) {
	return predict(t, LimitVocab(input, t.numTokens))
}
