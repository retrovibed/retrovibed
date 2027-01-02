package ftux

import (
	"github.com/retrovibed/retrovibed/retroapi/deeppool"
	"github.com/retrovibed/retrovibed/retroapi/jsonx"
	"github.com/retrovibed/retrovibed/retroapi/userx"
	"github.com/retrovibed/retrovibed/shallows/community"
	"github.com/retrovibed/retrovibed/shallows/internal/fsx"
)

// PrepareDefaultCommunities returns the curated set of community subscription
// suggestions shown during first-time setup, caching them locally on first run.
func PrepareDefaultCommunities() (_ []*deeppool.Community, err error) {
	encoded, err := fsx.AutoCached(userx.DefaultConfigDir(userx.DefaultRelRoot(), "default.communities.json"), func() ([]byte, error) {
		return jsonx.Marshal([]*deeppool.Community{
			{
				Id:          "e54c2d7b-70f9-41fb-92f7-eeb0968f4be4",
				Description: "Retrovibed - neurals enabling various small AI driven functionality for retrovibed",
				Url:         community.CommunityURLFromDomain("neurals"),
			},
			{
				Id:          "8a2e8383-0e50-40a1-8af6-69d4f8c67cb0",
				Description: "Retrovibed - content publishing support",
				Url:         community.CommunityURLFromDomain("retropublish"),
			},
			{
				Id:          "4b43c380-89e5-44f0-a5a1-c4e0b52a4bef",
				Description: "Retrovibed - media metadata archives. posters, summary, descriptions. large, only recommended for the free tier, paid accounts include an api for this.",
				Url:         community.CommunityURLFromDomain("media"),
			},
			{
				Id:          "bcec0704-c71d-4ec8-9211-a58db90b2a25",
				Description: "Retrovibed - public content. plugins to search and discover freely available media (Internet Archive, Jamendo)",
				Url:         community.CommunityURLFromDomain("publiccontent"),
			},
		})

	})
	if err != nil {
		return nil, err
	}

	var out []*deeppool.Community
	return out, jsonx.Unmarshal(encoded, &out)
}
