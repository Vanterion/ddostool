//go:build !linux
// Cr. Vanterion
package fastxdp

const MaxBatch = 1024

type MmsgBatch struct{}

func NewMmsgBatch(fd, batch int) *MmsgBatch      { return &MmsgBatch{} }
func (b *MmsgBatch) Add(pkt []byte, dst [4]byte) {}
func (b *MmsgBatch) Flush() (int, error)         { return 0, nil }

type Xorshift struct{ state uint64 }

func NewXorshift(seed uint64) *Xorshift { return &Xorshift{} }
func (x *Xorshift) Uint64() uint64      { return 0 }
func (x *Xorshift) Uint32() uint32      { return 0 }
func (x *Xorshift) Intn(n int) int      { return 0 }

func OpenRawIPv4() (int, error) { return -1, nil }
