package glog
// PoolLogger PoolLogger is logger for the Pool.
// Supply an implementation which satisfies this interface
type PoolLogger interface {
	// Debug prints debug message with supplied args
	Debug(msg string, args ...any)
	// Info prints info message with supplied args
	Info(msg string, args ...any)
	// Warn prints warn message with supplied args
	Warn(msg string, args ...any)
	// Error prints error message with supplied args
	Error(msg string, args ...any)
}
