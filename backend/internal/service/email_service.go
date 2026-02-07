package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"
	"tips-jira/internal/model"
	"tips-jira/internal/repository"

	"gopkg.in/gomail.v2"
)

type EmailService struct {
	codeRepo *repository.VerificationCodeRepository
	smtpHost string
	smtpPort int
	smtpUser string
	smtpPass string
	from     string
}

func NewEmailService(
	codeRepo *repository.VerificationCodeRepository,
	smtpHost string,
	smtpPort int,
	smtpUser string,
	smtpPass string,
	from string,
) *EmailService {
	return &EmailService{
		codeRepo: codeRepo,
		smtpHost: smtpHost,
		smtpPort: smtpPort,
		smtpUser: smtpUser,
		smtpPass: smtpPass,
		from:     from,
	}
}

// SendVerificationCode 发送验证码
func (s *EmailService) SendVerificationCode(req model.SendCodeRequest) error {
	// 检查1分钟内是否已经发送过验证码
	if s.codeRepo.IsRateLimited(req.Email, time.Minute) {
		return errors.New("发送过于频繁，请1分钟后再试")
	}

	// 生成6位随机验证码
	code, err := s.generateCode()
	if err != nil {
		return err
	}

	// 保存验证码到数据库（5分钟有效期）
	verificationCode := &model.VerificationCode{
		Email:     req.Email,
		Code:      code,
		ExpiresAt: time.Now().Add(5 * time.Minute),
		Type:      req.Type,
	}

	if err := s.codeRepo.Create(verificationCode); err != nil {
		return err
	}

	// 发送邮件
	if err := s.sendEmail(req.Email, code, req.Type); err != nil {
		return err
	}

	return nil
}

// VerifyCode 验证验证码
func (s *EmailService) VerifyCode(req model.VerifyCodeRequest) error {
	// 查找验证码
	code, err := s.codeRepo.GetValidCode(req.Email, req.Code, req.Type)
	if err != nil {
		return errors.New("验证码无效或已过期")
	}

	// 检查是否已使用
	if code.Used {
		return errors.New("验证码已使用")
	}

	// 检查是否过期
	if time.Now().After(code.ExpiresAt) {
		return errors.New("验证码已过期")
	}

	// 标记为已使用
	if err := s.codeRepo.MarkAsUsed(code.ID); err != nil {
		return err
	}

	return nil
}

// SendCodeRequest 发送验证码请求
type SendCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
	Type  string `json:"type" binding:"required,oneof=register login"`
}

// VerifyCodeRequest 验证码验证请求
type VerifyCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required"`
	Type  string `json:"type" binding:"required,oneof=register login"`
}

// LoginWithEmailCodeRequest 邮箱验证码登录请求
type LoginWithEmailCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required"`
}

// RegisterWithEmailCodeRequest 邮箱验证码注册请求
type RegisterWithEmailCodeRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Email    string `json:"email" binding:"required,email"`
	Code     string `json:"code" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
}

// generateCode 生成6位随机数字验证码
func (s *EmailService) generateCode() (string, error) {
	const digits = "0123456789"
	code := make([]byte, 6)

	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		code[i] = digits[n.Int64()]
	}

	return string(code), nil
}

// sendEmail 发送邮件
func (s *EmailService) sendEmail(toEmail, code, codeType string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", s.from)
	m.SetHeader("To", toEmail)

	subject := "Tips Jira 验证码"
	body := ""

	if codeType == "register" {
		subject = "Tips Jira 注册验证码"
		body = fmt.Sprintf(`
			<h2>欢迎注册 Tips Jira</h2>
			<p>您的验证码是：<strong style="font-size: 24px; color: #1890ff;">%s</strong></p>
			<p>验证码5分钟内有效，请尽快完成注册。</p>
			<p>如果您没有注册 Tips Jira，请忽略此邮件。</p>
		`, code)
	} else if codeType == "login" {
		subject = "Tips Jira 登录验证码"
		body = fmt.Sprintf(`
			<h2>Tips Jira 登录验证码</h2>
			<p>您的验证码是：<strong style="font-size: 24px; color: #1890ff;">%s</strong></p>
			<p>验证码5分钟内有效，请尽快完成登录。</p>
			<p>如果您没有登录 Tips Jira，请忽略此邮件。</p>
		`, code)
	}

	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	d := gomail.NewDialer(s.smtpHost, s.smtpPort, s.smtpUser, s.smtpPass)
	return d.DialAndSend(m)
}
