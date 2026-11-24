package config

import "fmt"

// validatePlugins 校验插件上传与进程启动的边界值。
// 与源仓库一致的约束：上传体积 1B..1GiB，解压体积 >= 上传体积且 <= 2GiB，启动超时 1..120s。
func validatePlugins(c *Config) error {
	if c.Plugins.MaxUploadBytes <= 0 || c.Plugins.MaxUploadBytes > 1024*1024*1024 {
		return fmt.Errorf("plugins.max_upload_bytes must be between 1 and 1073741824")
	}
	if c.Plugins.MaxUncompressedBytes < c.Plugins.MaxUploadBytes || c.Plugins.MaxUncompressedBytes > 2*1024*1024*1024 {
		return fmt.Errorf("plugins.max_uncompressed_bytes must be between max_upload_bytes and 2147483648")
	}
	if c.Plugins.StartTimeoutSeconds < 1 || c.Plugins.StartTimeoutSeconds > 120 {
		return fmt.Errorf("plugins.start_timeout_seconds must be between 1 and 120")
	}
	return nil
}
