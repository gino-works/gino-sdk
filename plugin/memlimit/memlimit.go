package memlimit

import (
	"fmt"
	"os"
	"runtime/debug"
	"strconv"

	ginosdkconstants "github.com/gino-works/gino-sdk/constants"
)

const goMemLimitEnv = "GOMEMLIMIT"

// Apply sets the go runtime's soft memory limit to gino's budget for the plugin
// (ginosdkconstants.GinoPluginMemoryLimitEnv), returning the limit set, or 0 when it set none: no
// budget (the worker has no memory limit), or GOMEMLIMIT set explicitly. The run/serve fucns in the
// sdk call this first, any other plugin doing go things should do the same.
func Apply() (int64, error) {
	budget := os.Getenv(ginosdkconstants.GinoPluginMemoryLimitEnv)
	if budget == "" {
		return 0, nil
	}

	if os.Getenv(goMemLimitEnv) != "" {
		return 0, nil
	}

	limit, err := strconv.ParseInt(budget, 10, 64)
	if err != nil || limit <= 0 {
		return 0, fmt.Errorf(
			"%s %q: not a positive number of bytes",
			ginosdkconstants.GinoPluginMemoryLimitEnv,
			budget,
		)
	}

	debug.SetMemoryLimit(limit)

	return limit, nil
}
