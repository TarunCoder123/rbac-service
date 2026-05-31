package response

import (
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type AuthResult struct {
    UID         uuid.UUID
    Email       string
    AccountType string
    ProjectID   string
    ProjectRole string
    SessionID   string
}

type ActivityLog struct {
    UserID      string
    Email       string
    AccountType string
    IP          string
    UserAgent   string
    Path        string
    Method      string
    StatusCode  int
    Action      string
}

type APIResponse struct {
    Error   bool        `json:"error"`
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data"`
}

func SuccessResponse(c *gin.Context, code int, message string, data interface{}) {
    c.JSON(code, APIResponse{Error: false, Code: code, Message: message, Data: data})
}

func ErrorResponse(c *gin.Context, code int, message string) {
    c.JSON(code, APIResponse{Error: true, Code: code, Message: message, Data: nil})
}