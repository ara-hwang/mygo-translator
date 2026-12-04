//go:build !windows

package core

import (
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

func detectSystemSpecs(modelsDir string) SystemSpecs {
	return SystemSpecs{
		TotalRAMBytes: detectUnixRAM(),
		FreeDiskBytes: detectFreeDiskBytes(modelsDir),
	}
}

func detectUnixRAM() uint64 {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "MemTotal:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return 0
		}
		kb, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return 0
		}
		return kb * 1024
	}
	return 0
}

func detectFreeDiskBytes(dir string) uint64 {
	target := existingParentDir(dir)
	if target == "" {
		return 0
	}
	var st unix.Statfs_t
	if err := unix.Statfs(target, &st); err != nil {
		return 0
	}
	return st.Bavail * uint64(st.Bsize)
}
