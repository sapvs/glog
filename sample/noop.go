package sample

import "github.com/sapvs/glog"

// NOOPLogger sample logger, logs nothing
type NOOPLogger struct{}

func (p *NOOPLogger) Debug(msg string, args ...any) {}
func (p *NOOPLogger) Info(msg string, args ...any)  {}
func (p *NOOPLogger) Warn(msg string, args ...any)  {}
func (p *NOOPLogger) Error(msg string, args ...any) {}

var _ glog.Logger = &NOOPLogger{}
