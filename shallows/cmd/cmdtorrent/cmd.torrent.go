package cmdtorrent

type cmdImports struct {
	Peer      importPeer      `cmd:"" help:"import torrents from a specific peer and a list of magnet urls"`
	Directory importDirectory `cmd:"" help:"import torrents directly from a directory"`
}

type cmdExports struct {
	Query exportQuery `cmd:"" help:"search torrents and emit them as jsonl, --format magnet pipes into import peer, --format media into the known media query command"`
}

type Commands struct {
	Verify   filesystemVerify `cmd:"" help:"verify torrents stored on disk and regenerate bitmaps"`
	Import   cmdImports       `cmd:"" help:"import torrents using various strategies"`
	Export   cmdExports       `cmd:"" help:"export torrents using various strategies"`
	Magnet   cmdMagnet        `cmd:"" help:"insert magnet links for download"`
	Pause    cmdPause         `cmd:"" help:"pause downloading torrents, keeps their downloaded data"`
	Resume   cmdResume        `cmd:"" help:"start downloading paused torrents, keeps their downloaded data"`
	Reset    cmdReset         `cmd:"" help:"remove the downloaded data and progress of torrents and download them again"`
	Download cmdDownload      `cmd:"" help:"test util for downloading a torrent, primarily used to ensure working torrent library, does not persist anything. use kill -s USR1 to dump statistics"`
	DHT      cmdDHTTest       `cmd:"" help:"test utility for ensuring dht behaviors"`
	Inspect  cmdInspect       `cmd:"" help:"print diagnostic information about torrent file"`
}
