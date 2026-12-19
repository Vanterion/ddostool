//go:build !linux
// Cr. Vanterion
package raw

import (
	"context"
	"errors"

	"ddostool/internal/stats"
)

func RunAttack(ctx context.Context, mode, ip string, port, dur, threads int, st *stats.Job) error {
	return errors.New("raw attack requires Linux (sendmmsg + IP_HDRINCL) — use WSL or Linux VM")
}
