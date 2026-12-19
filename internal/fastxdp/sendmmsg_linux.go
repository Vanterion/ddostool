//go:build linux
// Cr. Vanterion
package fastxdp

import (
	"syscall"
	"unsafe"

	"ddostool/internal/preset"
)

const MaxBatch = 1024

type MmsgBatch struct {
	fd   int
	msgs []syscall.Mmsghdr
	iovs []syscall.Iovec
	sas  []syscall.RawSockaddrInet4
	len  int
}

func NewMmsgBatch(fd, batch int) *MmsgBatch {
	if batch <= 0 {
		batch = preset.Current.Batch
	}
	if batch <= 0 || batch > MaxBatch {
		batch = 128
	}
	return &MmsgBatch{
		fd:   fd,
		msgs: make([]syscall.Mmsghdr, batch),
		iovs: make([]syscall.Iovec, batch),
		sas:  make([]syscall.RawSockaddrInet4, batch),
	}
}

func (b *MmsgBatch) Add(pkt []byte, dst [4]byte) {
	if b.len >= len(b.msgs) || len(pkt) == 0 {
		return
	}
	i := b.len
	b.iovs[i] = syscall.Iovec{Base: &pkt[0], Len: uint64(len(pkt))}
	b.sas[i] = syscall.RawSockaddrInet4{Family: syscall.AF_INET, Addr: dst}
	b.msgs[i] = syscall.Mmsghdr{
		Hdr: syscall.Msghdr{
			Name:    (*byte)(unsafe.Pointer(&b.sas[i])),
			Namelen: syscall.SizeofSockaddrInet4,
			Iov:     &b.iovs[i],
			Iovlen:  1,
		},
	}
	b.len++
}

func (b *MmsgBatch) Flush() (int, error) {
	if b.len == 0 {
		return 0, nil
	}
	n, _, errno := syscall.Syscall6(
		syscall.SYS_SENDMMSG,
		uintptr(b.fd),
		uintptr(unsafe.Pointer(&b.msgs[0])),
		uintptr(b.len),
		0, 0, 0,
	)
	b.len = 0
	if errno != 0 {
		return int(n), errno
	}
	return int(n), nil
}

type Xorshift struct{ state uint64 }

func NewXorshift(seed uint64) *Xorshift {
	if seed == 0 {
		seed = 0x9e3779b97f4a7c15
	}
	return &Xorshift{state: seed}
}

func (x *Xorshift) Uint64() uint64 {
	s := x.state
	s ^= s << 13
	s ^= s >> 7
	s ^= s << 17
	x.state = s
	return s
}

func (x *Xorshift) Uint32() uint32 { return uint32(x.Uint64()) }

func (x *Xorshift) Intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(x.Uint64() % uint64(n))
}

func OpenRawIPv4() (int, error) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_RAW)
	if err != nil {
		return -1, err
	}
	if err := syscall.SetsockoptInt(fd, syscall.IPPROTO_IP, syscall.IP_HDRINCL, 1); err != nil {
		syscall.Close(fd)
		return -1, err
	}
	buf := preset.Current.Sndbuf
	if buf <= 0 {
		buf = 8 << 20
	}
	syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_SNDBUF, buf)
	return fd, nil
}
