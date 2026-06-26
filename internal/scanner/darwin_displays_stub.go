//go:build !darwin

package scanner

import "context"

func detectDarwinDisplays(context.Context) ([]GPUInfo, error) {
	return nil, nil
}
