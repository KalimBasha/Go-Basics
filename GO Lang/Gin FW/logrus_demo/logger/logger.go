package logger

import (
	"fmt"
	"logrus_demo/config"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	logger "github.com/sirupsen/logrus"
)

func Init(){
	customFormatter := new(logger.JSONFormatter)
	customFormatter.TimestampFormat = "2026-01-02 03:03:03"
	logger.SetFormatter(customFormatter)
	logger.SetReportCaller(true)
	loglevel := config.Appconfig.GetString("logging.level")
	setLogLevel(loglevel)
	if config.Appconfig.GetBool("Logging.stdout"){
		logger.New().Out = os.Stdout
	}else{
		file, err := os.OpenFile(config.Appconfig.GetString("Logging.path"),os.O_CREATE | os.O_WRONLY | os.O_APPEND, 0666)
		if err == nil{
			logger.SetOutput(file)
		}else{
			fmt.Println("Failed to log to file",err.Error())
		}
	}
}


func setLogLevel(loglevel string){
	switch strings.ToLower(loglevel){
	case "debug":
		logger.SetLevel(logger.DebugLevel)
	case "info":
		logger.SetLevel(logger.InfoLevel)
	case "warn":
		logger.SetLevel(logger.WarnLevel)
	case "error":
		logger.SetLevel(logger.ErrorLevel)
	default:
		logger.SetLevel(logger.DebugLevel)
	}
}

// Loginfo ...
func LogInfo(message string, c *gin.Context){
	logger.WithFields(logger.Fields{
		"path":c.Request.RequestURI,
		"x-request-id":c.Request.Header.Get("x-request-id"),
		"version":c.Request.Header.Get("version"),
	}).Info(message)
}


//LogError ...
func LogError(message string,err error,c *gin.Context){
	logger.WithFields(logger.Fields{
		"path":c.Request.RequestURI,
		"err":err.Error(),
		"x-request-id":c.Request.Header.Get("x-request-id"),
		"version":c.Request.Header.Get("version"),
	}).Error(message)
}


//LogFatal ...
func LogFatal(message string,err error,c *gin.Context){
	logger.WithFields(logger.Fields{
		"path":c.Request.RequestURI,
		"err":err.Error(),
		"x-request-id":c.Request.Header.Get("x-request-id"),
		"version":c.Request.Header.Get("version"),
	}).Fatal(message)
}


//LogDebug
func LogDebug(message string, path string, xRequestID string,errors error){
	logger.WithFields(logger.Fields{
		"path":path,
		"x-request-id":xRequestID,
		"version":config.Appconfig.GetString("version"),
		"err":"N/A",
	}).Debug(message)
}


//Panic will exit with statuscode 2
func PanicLn(message string){
	logger.Panicln(message)
}

//Fatal will exit with statuscode 1
func FatalLn(message string){
	logger.Fatalln(message)
}

//Just log the message as info
func InfoLn(message string){
	logger.Infoln(message)
}

//Just log the message as warn
func WarnLn(message string){
	logger.Warnln(message)
}

//Just log the message as debug
func DebugLn(message string){
	logger.Debugln(message)
}

//Just log the message as debug
func PrintLn(message string){
	logger.Print(message)
}