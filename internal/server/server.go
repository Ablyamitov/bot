package server

import (
	"context"
	"fmt"

	"github.com/Ablyamitov/bot/internal/http"
	npb "github.com/Ablyamitov/protobuf-notification/proto"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

type Server struct {
	app     *fiber.App
	handler *http.FiberHandler
}

func NewServer(notificationClient npb.NotificationServiceClient) *Server {
	serverHandler := http.NewFiberHandler(notificationClient)
	app := fiber.New()
	app.Use(cors.New())
	return &Server{
		handler: serverHandler,
		app:     app,
	}
}

func (s *Server) Run(ctx context.Context, host string, port string) error {
	addr := fmt.Sprintf("%s:%s", host, port)
	s.registerRoutes()
	if err := s.app.Listen(addr); err != nil {
		ctx.Done()
		return err
	}
	return nil
}

func (s *Server) registerRoutes() {
	s.app.Post("/api/send-code", s.handler.HandleSendCode)
	s.app.Post("/api/verify-code", s.handler.HandleVerifyCode)
	s.app.Post("/api/process-email", s.handler.HandleProcessEmail)
	s.app.Get("/api/confirm-email", s.handler.HandleEmailConfirmation)

	s.app.Post("/api/validate-auth-token", s.handler.HandleValidateAuthToken)
}
