package dto

type CreateUserRequest struct {
	UserName string `json:"name" binding:"required"`
	Role     string `json:"role" binding:"required"`
	Password string `json:"password" binding:"required"`
}
