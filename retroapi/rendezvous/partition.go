package rendezvous

import (
	"crypto/md5"
	"io"

	"github.com/retrovibed/retrovibed/retroapi/cryptox"
	"github.com/retrovibed/retrovibed/retroapi/uuidx"
)

// Partitions generates n seeded partitions, nodes agreeing on n and the seed agree on the partition of every key.
func Partitions(n uint16, s io.Reader) *Partition {
	return &Partition{
		parts: SeededN(n, s),
	}
}

const (
	DefaultPartitionCount uint16 = 128
	DefaultPartitionSeed         = "retrovibed-ddisc"
)

// DefaultPartitions generates the partitions used by daemons running with the default settings.
func DefaultPartitions() *Partition {
	return Partitions(DefaultPartitionCount, cryptox.NewChaCha8(DefaultPartitionSeed))
}

type Partition struct {
	parts []Paired[uuidx.UUID]
}

// Max returns the partition owning the key.
func (t Partition) Max(k []byte) uuidx.UUID {
	return Max(
		k,
		func(v Paired[uuidx.UUID]) []byte { return v.N.Bytes() },
		t.parts...,
	).N
}

// Digest identifies the generated partitions, nodes with equal digests agree on the partition of every key.
func (t Partition) Digest() uuidx.UUID {
	h := md5.New()
	for _, p := range t.parts {
		h.Write(p.N[:])
	}

	return uuidx.FromBytesOrNil(h.Sum(nil))
}
