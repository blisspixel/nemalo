//go:build !windows

package launch

import "context"

func platformOpenURL(ctx context.Context, rawURL string) error {
	return platformOpen(ctx, rawURL)
}
