package logger

import (
	"os"

	"github.com/rs/zerolog"
)

var Logger zerolog.Logger

func Init(filePath string){
	logFile,err:=os.OpenFile(filePath,os.O_CREATE|os.O_WRONLY|os.O_APPEND,0666)
	if err!=nil{
		Logger=zerolog.New(os.Stderr).With().Timestamp().Logger()
		Logger.Warn().Err(err).Msg("Failed to log to file,using default stderr")
	}
	Logger=zerolog.New(logFile).With().Timestamp().Logger()
}