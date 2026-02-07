package service

import (
	"errors"
	"time"
	"tips-jira/internal/model"
	"tips-jira/internal/repository"

	"github.com/golang-jwt/jwt/v5"
)

type UserService struct {
	repo        *repository.UserRepository
	emailService *EmailService
	jwtSecret   string
}

func NewUserService(repo *repository.UserRepository, emailService *EmailService, jwtSecret string) *UserService {
	return &UserService{
		repo:        repo,
		emailService: emailService,
		jwtSecret:   jwtSecret,
	}
}

// Register 用户注册
func (s *UserService) Register(req model.RegisterRequest) (*model.User, error) {
	// 检查用户名是否存在
	if _, err := s.repo.GetByUsername(req.Username); err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否存在
	if _, err := s.repo.GetByEmail(req.Email); err == nil {
		return nil, errors.New("邮箱已被注册")
	}

	// 创建用户
	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Nickname: req.Nickname,
	}

	if user.Nickname == "" {
		user.Nickname = req.Username
	}

	// 加密密码
	if err := user.HashPassword(req.Password); err != nil {
		return nil, err
	}

	// 保存到数据库
	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login 用户登录
func (s *UserService) Login(req model.LoginRequest) (*model.LoginResponse, error) {
	// 查找用户
	user, err := s.repo.GetByUsername(req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	// 验证密码
	if !user.CheckPassword(req.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	// 生成 JWT Token
	token, err := s.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

// GenerateToken 生成 JWT Token
func (s *UserService) GenerateToken(userID uint) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(), // 7天过期
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

// ValidateToken 验证 Token
func (s *UserService) ValidateToken(tokenString string) (uint, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return 0, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID := uint(claims["user_id"].(float64))
		return userID, nil
	}

	return 0, errors.New("无效的 token")
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id uint) (*model.User, error) {
	return s.repo.GetByID(id)
}

// RegisterWithEmailCode 邮箱验证码注册
func (s *UserService) RegisterWithEmailCode(req model.RegisterWithEmailCodeRequest) (*model.User, error) {
	// 验证验证码
	verifyReq := model.VerifyCodeRequest{
		Email: req.Email,
		Code:  req.Code,
		Type:  "register",
	}
	if err := s.emailService.VerifyCode(verifyReq); err != nil {
		return nil, err
	}

	// 检查用户名是否存在
	if _, err := s.repo.GetByUsername(req.Username); err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 检查邮箱是否存在
	if _, err := s.repo.GetByEmail(req.Email); err == nil {
		return nil, errors.New("邮箱已被注册")
	}

	// 创建用户
	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Nickname: req.Nickname,
	}

	if user.Nickname == "" {
		user.Nickname = req.Username
	}

	// 加密密码
	if err := user.HashPassword(req.Password); err != nil {
		return nil, err
	}

	// 保存到数据库
	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// LoginWithEmailCode 邮箱验证码登录
func (s *UserService) LoginWithEmailCode(req model.LoginWithEmailCodeRequest) (*model.LoginResponse, error) {
	// 验证验证码
	verifyReq := model.VerifyCodeRequest{
		Email: req.Email,
		Code:  req.Code,
		Type:  "login",
	}
	if err := s.emailService.VerifyCode(verifyReq); err != nil {
		return nil, err
	}

	// 查找用户
	user, err := s.repo.GetByEmail(req.Email)
	if err != nil {
		return nil, errors.New("邮箱未注册")
	}

	// 生成 JWT Token
	token, err := s.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}
