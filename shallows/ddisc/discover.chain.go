package ddisc

import (
	"context"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/retrovibed/retrovibed/retroapi/searchplugin"
)

// ChainRecommenders asks every recommender in turn as a single searchplugin.R,
// letting in-process recommenders (e.g. Openverse) sit beside the wasm plugins
// in the one slot callers accept. A failing recommender is reported through
// Err but does not stop the ones after it.
func ChainRecommenders(recommenders ...searchplugin.R) searchplugin.R {
	return chainRecommender(recommenders)
}

type chainRecommender []searchplugin.R

func (t chainRecommender) Recommend(ctx context.Context, mimetypes []string, limit uint, lang string, adult, public bool) iterx.Seq[*ddiscapi.Import] {
	seqs := make([]iterx.Seq[*ddiscapi.Import], 0, len(t))
	for _, r := range t {
		seqs = append(seqs, r.Recommend(ctx, mimetypes, limit, lang, adult, public))
	}

	return iterx.Chain(seqs...)
}
