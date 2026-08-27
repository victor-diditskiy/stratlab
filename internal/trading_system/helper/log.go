package helper

import "log"

func LogInfo(message string, args ...interface{}) {
	log.Print(message)
}
