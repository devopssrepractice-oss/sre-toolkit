package cli

// Shared CLI state accessible by all sub-commands without import cycles.

var (
	outputFmt string = "table"
	verbose   bool
	logFormat string = "text"
)

func SetOutputFormat(f string) { outputFmt = f }
func GetOutputFormat() string  { return outputFmt }

func SetVerbose(v bool) { verbose = v }
func IsVerbose() bool   { return verbose }

func SetLogFormat(f string) { logFormat = f }
func GetLogFormat() string  { return logFormat }
func IsJSONLog() bool       { return logFormat == "json" }
