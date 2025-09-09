package jsonginresponseutils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

/* ResponseMeta can hold pagination or extra metadata */
type ResponseMeta struct {
	Page       int `json:"page,omitempty"`
	PerPage    int `json:"per_page,omitempty"`
	TotalPages int `json:"total_pages,omitempty"`
	TotalCount int `json:"total_count,omitempty"`
}

/* APIResponse is the standard response wrapper */
type APIResponse struct {
	Status  bool   `json:"status"`
	Code    int    `json:"code"`
	Data    any    `json:"data"`
	Meta    any    `json:"meta,omitempty"`
	Message string `json:"message"`
}

/* Read JSON request body */
func ReadJSON(c *gin.Context, input any) error {
	/*
		- `input` should be a pointer to your struct
		- Automatically binds request JSON into the struct
		- Returns error if JSON is invalid
	*/
	if err := c.ShouldBindJSON(input); err != nil {
		/* You can standardize error response here if you like */
		ErrorJSON(c, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return err
	}
	return nil
}

/* WriteJSON sends a success response */
func WriteJSON(c *gin.Context, code int, data any, meta any, message string) {
	c.JSON(code, gin.H{
		"apiRes": APIResponse{
			Status:  true,
			Code:    code,
			Data:    data,
			Meta:    meta,
			Message: message,
		},
	})
}

/* ErrorJSON sends an error response */
func ErrorJSON(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{
		"apiRes": APIResponse{
			Status:  false,
			Code:    code,
			Data:    struct{}{}, /* return empty object instead of null */
			Meta:    struct{}{},
			Message: message,
		},
	})
}
