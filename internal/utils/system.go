package utils

import "os"

// GetHostname 获取主机名
func GetHostname() (string, error) {
	return os.Hostname()
}
