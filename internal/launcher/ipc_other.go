//go:build !linux && !darwin && !freebsd

package launcher

func clientFIFO() string                         { return "" }
func sendIPC(path, command string) (bool, error) { return false, nil }
