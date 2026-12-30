package media

import (
	"time"

	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/internal/grpcx"
	"github.com/retrovibed/retrovibed/shallows/internal/langx"
	"github.com/retrovibed/retrovibed/shallows/internal/torrentx"
	"github.com/retrovibed/retrovibed/shallows/tracking"
)

type DownloadOption func(*Download)

func MetadataFromDownload(dl *Download) (md tracking.Metadata, err error) {
	md = tracking.NewMetadata(new(int160.Zero()))
	md.Bytes = dl.Bytes
	md.Downloaded = dl.Downloaded
	md.Peers = uint16(dl.Peers)
	md.Seeding = dl.Distributing

	if md.PausedAt, err = grpcx.DecodeTime(dl.PausedAt); err != nil {
		return md, err
	}
	if md.InitiatedAt, err = grpcx.DecodeTime(dl.InitiatedAt); err != nil {
		return md, err
	}
	if md.VerifyAt, err = grpcx.DecodeTime(dl.VerifyAt); err != nil {
		return md, err
	}
	if md.CompletedAt, err = grpcx.DecodeTime(dl.CompletedAt); err != nil {
		return md, err
	}

	if m := dl.Media; m != nil {
		md.Description = m.Description
		md.KnownMediaID = m.KnownMediaId
		md.Mimetype = m.Mimetype
		md.EncryptionSeed = m.EncryptionSeed
	}

	return md, nil
}

func DownloadOptionFromTorrentMetadata(cc tracking.Metadata) DownloadOption {
	return func(c *Download) {
		c.Media = new(langx.Clone(Media{}, MediaOptionFromTorrentMetadata(cc)))
		c.Bytes = cc.Bytes
		c.Downloaded = cc.Downloaded
		c.Peers = uint32(cc.Peers)
		c.PausedAt = grpcx.EncodeTime(cc.PausedAt)
		c.InitiatedAt = grpcx.EncodeTime(cc.InitiatedAt)
		c.VerifyAt = grpcx.EncodeTime(cc.VerifyAt)
		c.CompletedAt = grpcx.EncodeTime(cc.CompletedAt)
		c.Distributing = cc.Seeding
		c.Path = int160.FromBytes(cc.Infohash).String()
	}
}

// DownloadOptionProgress sets how much of an http download has been transferred (see ddisc.Transfer).
func DownloadOptionProgress(downloaded uint64) DownloadOption {
	return func(c *Download) {
		c.Downloaded = downloaded
	}
}

// DownloadOptionCompleted marks the download as finished.
func DownloadOptionCompleted(at time.Time) DownloadOption {
	return func(c *Download) {
		c.CompletedAt = grpcx.EncodeTime(at)
	}
}

// DownloadOptionFromDiscovered describes a download from its discovery.
// progress is unknown, so downloaded stays zero, see DownloadOptionProgress.
func DownloadOptionFromDiscovered(d ddisc.Discovered) DownloadOption {
	return func(c *Download) {
		id := d.ID
		// torrents are followed and tuned by their torrent, discoveries of published content have the id of the content.
		if d.Contentmime != mimex.HTTP {
			id = torrentx.HashUID(new(int160.FromBytes(d.Infohash)))
		}

		c.Media = &Media{
			Id:          id,
			Description: d.Title,
			Mimetype:    d.Contentmime,
			CreatedAt:   grpcx.EncodeTime(d.CreatedAt),
			UpdatedAt:   grpcx.EncodeTime(d.UpdatedAt),
		}
		c.Bytes = d.Bytes
		c.InitiatedAt = grpcx.EncodeTime(d.UpdatedAt)
	}
}

// DownloadOptionFromTorrent populates the live transfer state of the download from the torrent.
//
// completion is judged by bytes rather than the chunk counters (missing, unverified, outstanding),
// which are all zero for a piece that failed verification.
func DownloadOptionFromTorrent(t torrent.Torrent) DownloadOption {
	return func(c *Download) {
		cc := t.Stats()

		info := langx.Zero(t.Info())
		c.Bytes = uint64(info.TotalLength())
		c.Downloaded = cc.DownloadedOptimistic
		c.Peers = uint32(cc.ActivePeers)
		c.PeersHalf = uint32(cc.HalfOpenPeers)
		c.PeersAvailable = uint32(cc.TotalPeers)
		c.PeersSeeders = uint32(cc.Seeders)

		if c.Bytes > 0 && cc.Downloaded >= c.Bytes {
			c.CompletedAt = grpcx.EncodeTime(time.Now())
		}
	}
}
