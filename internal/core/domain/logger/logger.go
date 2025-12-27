package domain_logger

type Logger interface {
	Info(args ...any)
	Error(args ...any)
}
