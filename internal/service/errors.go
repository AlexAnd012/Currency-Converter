package service

type invalidArgsErr struct{ msg string }

func (e invalidArgsErr) Error() string { return e.msg }
func NewInvalidArgs(msg string) error  { return invalidArgsErr{msg} }
func IsInvalidArgs(err error) bool     { _, ok := err.(invalidArgsErr); return ok }

type upstreamErr struct{ msg string }

func (e upstreamErr) Error() string { return e.msg }
func NewUpstream(msg string) error  { return upstreamErr{msg} }
func IsUpstream(err error) bool     { _, ok := err.(upstreamErr); return ok }
