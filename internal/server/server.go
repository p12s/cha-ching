package server

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	"github.com/p12s/cha-ching/internal/config"
	"github.com/p12s/cha-ching/internal/presentation/rest"
	"github.com/p12s/cha-ching/internal/presentation/spec/swagger"
	"github.com/p12s/cha-ching/internal/usecase"
)

type Server struct {
	lg          *zap.Logger
	cfg         config.Config
	uc          usecase.UseCase
	engine      *gin.Engine
	restHandler *rest.Handler
}

//go:generate options-gen -out-filename=server_options.gen.go -from-struct=Options
type Options struct {
	cfg         config.Config   `validate:"required"`
	uc          usecase.UseCase `validate:"required"`
	restHandler rest.Handler    `validate:"required"`
}

func NewServer(opts Options) (*Server, error) {
	if err := opts.Validate(); err != nil {
		return nil, fmt.Errorf("server validate options: %v", err)
	}

	engine := gin.New()
	engine.Use(
		gin.Recovery(),
	)
	gin.SetMode(opts.cfg.App.Mode)

	return &Server{
		lg:          nil,
		cfg:         opts.cfg,
		uc:          opts.uc,
		engine:      engine,
		restHandler: &opts.restHandler,
	}, nil
}

func (s *Server) Run() {
	go func() {
		s.setupRoutes()

		err := s.engine.Run(fmt.Sprintf(":%d", s.cfg.App.Port))
		if err != nil {
			panic(err)
		}
	}()
}

func (s *Server) WaitShutdown() {
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	<-done
}

func (s *Server) setupRoutes() {
	health := s.engine.Group("/health")
	{
		health.GET("/liveness", s.restHandler.Liveness)
		health.GET("/readiness", s.restHandler.Readiness)
	}

	swagger.SwaggerInfo.Title = "Cha-ching service"
	swagger.SwaggerInfo.Description = `
		Automated multi-source income tracker for IT professionals, 
		adapts to irregular schedules, and boosts motivation with achievement-based updates
	`
	swagger.SwaggerInfo.Host = fmt.Sprintf("127.0.0.1:%d", s.cfg.App.Port)
	swagger.SwaggerInfo.BasePath = "/"

	s.engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
