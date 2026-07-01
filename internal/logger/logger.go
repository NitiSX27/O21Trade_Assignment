package logger

import "github.com/sirupsen/logrus"

func New(level string) *logrus.Logger {

	log := logrus.New()

	log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	logLevel, err := logrus.ParseLevel(level)

	if err != nil {
		logLevel = logrus.InfoLevel
	}

	log.SetLevel(logLevel)

	return log
}
