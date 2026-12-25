package router

import (
	"github.com/spf13/viper"
	"projectName/internal/handler"
	"projectName/pkg/jwt"
	"projectName/pkg/log"
)

type RouterDeps struct {
	Logger      *log.Logger
	Config      *viper.Viper
	JWT         *jwt.JWT
	UserHandler *handler.UserHandler
}
