package api

import "github.com/gin-gonic/gin"

type Config struct {
	Router *gin.Engine
}

func (app *Config) Routes() {
	app.Router.POST("/opt", app.SendSMS())
	app.Router.POST("/verifyOpt", app.verifySMS())
}
