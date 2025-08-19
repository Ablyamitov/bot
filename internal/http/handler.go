package http

import (
	"context"
	"log"
	"net/http"
	"strings"

	npb "github.com/Ablyamitov/protobuf-notification/proto"
	"github.com/gofiber/fiber/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type FiberHandler struct {
	notificationClient npb.NotificationServiceClient
}

func NewFiberHandler(notificationClient npb.NotificationServiceClient) *FiberHandler {
	return &FiberHandler{notificationClient: notificationClient}
}

func (h *FiberHandler) HandleSendCode(c *fiber.Ctx) error {
	method := "serverHandler.HandleSendCode"

	var sendCodeRequest struct {
		Email string `json:"email"`
	}

	if err := c.BodyParser(&sendCodeRequest); err != nil {
		log.Printf("%s: Error parsing request body: %v", method, err)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "incorrect data",
		})
	}
	if !strings.Contains(sendCodeRequest.Email, "@") {
		log.Printf("%s: incorrect email", method)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Некорректный email",
		})
	}
	email := sendCodeRequest.Email

	sendCodeResp, err := h.notificationClient.SendCode(c.Context(), &npb.SendCodeRequest{Email: email})
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": sendCodeResp.Success,
	})
}
func (h *FiberHandler) HandleVerifyCode(c *fiber.Ctx) error {
	method := "serverHandler.HandleVerifyCode"

	var verifyCodeRequest struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}

	if err := c.BodyParser(&verifyCodeRequest); err != nil {
		log.Printf("%s: Error parsing request body: %v", method, err)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "incorrect data",
		})
	}

	email, code := verifyCodeRequest.Email, verifyCodeRequest.Code

	verifyCodeResp, err := h.notificationClient.VerifyCode(c.Context(), &npb.VerifyCodeRequest{Code: code, Email: email})
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(http.StatusFound).JSON(fiber.Map{
		"success": verifyCodeResp.Success,
	})
}

func (h *FiberHandler) HandleProcessEmail(c *fiber.Ctx) error {
	method := "serverHandler.HandleProcessEmail"

	var emailRequest struct {
		Email        string `json:"email"`
		SmtpPassword string `json:"smtp_password"`
		UserChatID   int64  `json:"user_chat_id"`
	}

	if err := c.BodyParser(&emailRequest); err != nil {
		log.Printf("%s: Error parsing request body: %v", method, err)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "неверные данные",
		})
	}

	email, smtpPassword, userChatID := emailRequest.Email, emailRequest.SmtpPassword, emailRequest.UserChatID
	processEmailResp, err := h.notificationClient.ProcessEmail(c.Context(),
		&npb.ProcessEmailRequest{Email: email, SmtpPassword: smtpPassword, UserChatId: userChatID})

	rStatus := status.Convert(err)
	if rStatus != nil {
		switch rStatus.Code() {
		case codes.Internal:
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error": "Ошибка сервера, попробуйте позже.",
			})
		case codes.AlreadyExists:
			return c.Status(http.StatusConflict).JSON(fiber.Map{
				"error": "Пользователь с таким email уже существует.",
			})
		}

	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": processEmailResp.Message,
	})
}

func (h *FiberHandler) HandleEmailConfirmation(c *fiber.Ctx) error {
	token := c.Query("token")

	_, err := h.notificationClient.ConfirmEmail(context.Background(), &npb.ConfirmEmailRequest{Token: token})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Ошибка подтверждения email, попробуйте ещё раз",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Ваш email успешно подтвержден!",
	})
}

func (h *FiberHandler) HandleValidateAuthToken(c *fiber.Ctx) error {
	method := "serverHandler.HandleValidateAuthToken"
	var req struct {
		ChatID int    `json:"chat_id"`
		Token  string `json:"token"`
	}
	if err := c.BodyParser(&req); err != nil {
		log.Printf("%s: Error parsing request body: %v", method, err)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "неверные данные",
		})
	}

	chatID, token := req.ChatID, req.Token

	validateAuthTokenResp, err := h.notificationClient.ValidateAuthToken(c.Context(),
		&npb.ValidateAuthTokenRequest{Token: token, UserChatId: int64(chatID)})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"valid": false,
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"valid": validateAuthTokenResp.Ok,
	})
}
