package logger

import (
	"io"
	"log"
	"os"
)

type Logger struct {
	*log.Logger
}

func New(out io.Writer) *Logger {
	if out == nil {
		out = os.Stdout
	}
	return &Logger{
		Logger: log.New(out, "", log.LstdFlags|log.LUTC),
	}
}
