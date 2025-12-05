package log

import (
	"bytes"
	"encoding/json"
	"flag"
	"net/http"
	"os"
	"reflect"
	"runtime"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	log "github.com/sirupsen/logrus"
)

var Logger *log.Logger

func GetFileAndLineNumber(pc uintptr, filename string, line int, _ bool) string {
	return filename + ":" + strconv.Itoa(line)
}

func GetFuncName(pc uintptr, _ string, _ int, _ bool) string {
	return runtime.FuncForPC(pc).Name() + "()"
}

func Info(msg interface{}) {
	// Check if msg is a string
	if str, ok := msg.(string); ok {
		Logger.WithFields(log.Fields{
			"log_location": GetFileAndLineNumber(runtime.Caller(1)),
			"resource":     GetFuncName(runtime.Caller(1)),
			"service":      os.Getenv("SERVICE_NAME"),
		}).Info(str)
	} else {
		// Check if msg is a struct
		value := reflect.ValueOf(msg)
		if value.Kind() == reflect.Struct {
			jsonMsg, err := json.Marshal(msg)
			if err == nil {
				Logger.WithFields(log.Fields{
					"log_location": GetFileAndLineNumber(runtime.Caller(1)),
					"resource":     GetFuncName(runtime.Caller(1)),
					"service":      os.Getenv("SERVICE_NAME"),
				}).Info(string(jsonMsg))
			}
		} else if err, ok := msg.(error); ok {
			Logger.WithFields(log.Fields{
				"log_location": GetFileAndLineNumber(runtime.Caller(1)),
				"resource":     GetFuncName(runtime.Caller(1)),
				"service":      os.Getenv("SERVICE_NAME"),
			}).Error(err.Error())
		} else {
			// Do nothing
		}
	}
}

func Warning(msg interface{}) {
	// Check if msg is a string
	if str, ok := msg.(string); ok {
		Logger.WithFields(log.Fields{
			"log_location": GetFileAndLineNumber(runtime.Caller(1)),
			"resource":     GetFuncName(runtime.Caller(1)),
			"service":      os.Getenv("SERVICE_NAME"),
		}).Warning(str)
	} else {
		// Check if msg is a struct
		value := reflect.ValueOf(msg)
		if value.Kind() == reflect.Struct {
			jsonMsg, err := json.Marshal(msg)
			if err == nil {
				Logger.WithFields(log.Fields{
					"log_location": GetFileAndLineNumber(runtime.Caller(1)),
					"resource":     GetFuncName(runtime.Caller(1)),
					"service":      os.Getenv("SERVICE_NAME"),
				}).Warning(string(jsonMsg))
			}
		} else if err, ok := msg.(error); ok {
			Logger.WithFields(log.Fields{
				"log_location": GetFileAndLineNumber(runtime.Caller(1)),
				"resource":     GetFuncName(runtime.Caller(1)),
				"service":      os.Getenv("SERVICE_NAME"),
			}).Error(err.Error())
		} else {
			// Do nothing
		}
	}
}

func Error(msg interface{}) {
	// Check if msg is a string
	if str, ok := msg.(string); ok {
		Logger.WithFields(log.Fields{
			"log_location": GetFileAndLineNumber(runtime.Caller(1)),
			"resource":     GetFuncName(runtime.Caller(1)),
			"service":      os.Getenv("SERVICE_NAME"),
		}).Error(str)
	} else {
		// Check if msg is a struct
		value := reflect.ValueOf(msg)
		if value.Kind() == reflect.Struct {
			jsonMsg, err := json.Marshal(msg)
			if err == nil {
				Logger.WithFields(log.Fields{
					"log_location": GetFileAndLineNumber(runtime.Caller(1)),
					"resource":     GetFuncName(runtime.Caller(1)),
					"service":      os.Getenv("SERVICE_NAME"),
				}).Error(string(jsonMsg))
			}
		} else if err, ok := msg.(error); ok {
			Logger.WithFields(log.Fields{
				"log_location": GetFileAndLineNumber(runtime.Caller(1)),
				"resource":     GetFuncName(runtime.Caller(1)),
				"service":      os.Getenv("SERVICE_NAME"),
			}).Error(err.Error())
		} else {
			// Do nothing
		}
	}
}

type ginBodyLogger struct {
	gin.ResponseWriter
	body bytes.Buffer
}

func (g *ginBodyLogger) Write(b []byte) (int, error) {
	g.body.Write(b)
	return g.ResponseWriter.Write(b)
}

func HTTPLogging(logger *logrus.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if flag.Lookup("test.v") != nil {
			ctx.Next()
			return
		}
		ginBodyLogger := &ginBodyLogger{
			body:           bytes.Buffer{},
			ResponseWriter: ctx.Writer,
		}
		ctx.Writer = ginBodyLogger
		var req interface{}
		// Ignore error, not all request need binding
		// This will make the body consumed early. Leave it here for future reference.
		// We need to find a way to read the body more than once
		//_ = ctx.ShouldBindBodyWith(&req, binding.JSON)
		data, err := json.Marshal(req)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, err.Error())
			return
		}
		ctx.Next()
		logger.WithFields(log.Fields{
			"level":           "info",
			"status_code":     ctx.Writer.Status(),
			"resource_method": ctx.Request.Method,
			"resource":        ctx.Request.URL.Path,
			"resource_type":   "http",
			"query_params":    ctx.Request.URL.Query(),
			"context": log.Fields{
				"payload": string(data),
			},
			"service": os.Getenv("SERVICE_NAME"),
		}).Info("request details")
	}
}
