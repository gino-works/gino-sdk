package constants

import "os"

// plugin related bits.
const (
	GinoPluginContractVersion             = "v2"
	GinoPluginBinaryPath                  = "/work/plugin"
	GinoPluginSockDir                     = "/tmp"
	GinoPluginSocketPath                  = "/tmp/gino.sock"
	GinoPluginSocketEnv                   = "GINO_PLUGIN_SOCKET"
	GinoPluginSocketPerms     os.FileMode = 0o600
	GinoPluginLogLevelEnv                 = "GINO_PLUGIN_LOG_LEVEL"

	// GinoPluginMemoryLimitEnv is the plugin's memory budget in bytes: its share of the worker
	// container's memory limit, gino and non heap memory held back. Language neutral -- a plugin
	// applies it however its runtime can (go plugins on this sdk: see plugin/memlimit). Unset when
	// the worker has no memory limit.
	GinoPluginMemoryLimitEnv = "GINO_PLUGIN_MEMORY_LIMIT"
)
