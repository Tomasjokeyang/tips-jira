package api

import (
	"log"
	"net/http"
	"tips-jira/internal/model"
	"tips-jira/internal/service"

	"github.com/gin-gonic/gin"
)

type EmailHandler struct {
	emailService *service.EmailService
	userService  *service.UserService
}

func NewEmailHandler(emailService *service.EmailService, userService *service.UserService) *EmailHandler {
	return &EmailHandler{
		emailService: emailService,
		userService:  userService,
	}
}

// SendVerificationCode 发送验证码
func (h *EmailHandler) SendVerificationCode(c *gin.Context) {
	var req model.SendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("📧 发送验证码请求: email=%s, type=%s", req.Email, req.Type)

	if err := h.emailService.SendVerificationCode(req); err != nil {
		log.Printf("❌ 发送验证码失败: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("✅ 验证码已发送: email=%s", req.Email)
	c.JSON(http.StatusOK, gin.H{"message": "验证码已发送，请查收邮件"})
}

// RegisterWithEmailCode 邮箱验证码注册
func (h *EmailHandler) RegisterWithEmailCode(c *gin.Context) {
	var req model.RegisterWithEmailCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("📝 邮箱验证码注册请求: username=%s, email=%s", req.Username, req.Email)

	user, err := h.userService.RegisterWithEmailCode(req)
	if err != nil {
		log.Printf("❌ 注册失败: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("✅ 注册成功: user_id=%d, username=%s", user.ID, user.Username)
	c.JSON(http.StatusCreated, user)
}

// LoginWithEmailCode 邮箱验证码登录
func (h *EmailHandler) LoginWithEmailCode(c *gin.Context) {
	var req model.LoginWithEmailCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("🔐 邮箱验证码登录请求: email=%s", req.Email)

	resp, err := h.userService.LoginWithEmailCode(req)
	if err != nil {
		log.Printf("❌ 登录失败: %v", err)
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	log.Printf("✅ 登录成功: user_id=%d", resp.User.ID)
	c.JSON(http.StatusOK, resp)
}
