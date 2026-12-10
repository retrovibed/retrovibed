package cmdddisc_test

import (
	"bytes"
	"net/netip"
	"testing"

	"github.com/alecthomas/kong"
	"github.com/james-lawrence/torrent"
	"github.com/james-lawrence/torrent/autobind"
	"github.com/james-lawrence/torrent/dht"
	"github.com/james-lawrence/torrent/dht/int160"
	"github.com/james-lawrence/torrent/storage"
	"github.com/james-lawrence/torrent/torrenttestx"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
	"github.com/retrovibed/retrovibed/shallows/cmd/cmdddisc"
	cmdtestx "github.com/retrovibed/retrovibed/shallows/cmd/cmdtestx/v2"
	"github.com/retrovibed/retrovibed/shallows/ddisc"
	"github.com/retrovibed/retrovibed/shallows/ddisc/ddisctorrent"
	"github.com/retrovibed/retrovibed/shallows/internal/slicesx"
	"github.com/retrovibed/retrovibed/shallows/internal/sqltestx"
	"github.com/stretchr/testify/require"
)

func TestMediaQuery(t *testing.T) {
	t.Run("finds media known to a peer", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		id := uuidx.NewV7().String()

		pdb := sqltestx.Metadatabase(t)
		defer pdb.Close()

		rid := int160.Random()
		record := ddisc.NewDiscovered(&rid, ddisc.DiscoveredOptionKnownMedia(id), ddisc.DiscoveredOptionAutoMagnet)
		require.NoError(t, ddisc.DiscoveredInsertWithDefaults(ctx, pdb, record).Scan(&record))

		ptm := dht.DefaultMuxer().
			Method(ddisctorrent.MethodSearch, ddisctorrent.NewSearch(pdb))
		pdht, err := dht.NewServer(
			32,
			dht.OptionMuxer(ptm),
		)
		require.NoError(t, err)

		tpeerdir := t.TempDir()
		tpeer := torrenttestx.ClientWithDHT(
			t,
			pdht,
			autobind.New(),
			torrent.NewMetadataCache(tpeerdir),
			storage.NewFile(tpeerdir),
			torrent.ClientConfigExtension(ddisctorrent.ExtensionName),
		)
		defer tpeer.Close()

		var buf bytes.Buffer

		peers := slicesx.MapTransform(func(n netip.AddrPort) string { return n.String() }, torrenttestx.AddrPorts(tpeer)...)

		kctx, err := cmdtestx.New(t, &cmdddisc.Commands{}).Options(cmdtestx.Standard(t), kong.Writers(nil, &buf)).Parse(
			append([]string{
				"media",
				"query",
				"--no-bootstrap",
				"--timeout", "2s",
				"--wait", "3s",
				id,
			},
				peers...,
			)...,
		)

		require.NoError(t, err)
		require.NoError(t, kctx.Run())

		require.Contains(t, buf.String(), id)
	})
}
