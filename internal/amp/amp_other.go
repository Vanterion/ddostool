//go:build !linux
// Cr. Vanterion
package amp

import (
	"context"
	"errors"

	"ddostool/internal/stats"
)

func Run(ctx context.Context, vec string, reflectors []string,
	victim string, dur, thr int, st *stats.Job) error {
	return errors.New("amp requires Linux (sendmmsg raw socket) — run in WSL or Linux VM")
}

func RunPool(ctx context.Context, vec string, reflectorFiles []string,
	victim string, dur, thr int, st *stats.Job) error {
	return errors.New("amp requires Linux")
}
