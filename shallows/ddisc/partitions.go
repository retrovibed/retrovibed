package ddisc

import (
	"io"

	"github.com/retrovibed/retrovibed/retroapi/rendezvous"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
)

type Partition = rendezvous.Partition

func Partitions(n uint16, s io.Reader) *Partition {
	return rendezvous.Partitions(n, s)
}

func PartitionsDigest(p *Partition) uuidx.UUID {
	return p.Digest()
}
