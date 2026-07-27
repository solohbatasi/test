package validation

import (
	"errors"
	"fmt"
	"net/mail"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

type Pagination struct {
	Page     int `form:"page" binding:"omitempty,min=1,max=1000000"`
	PageSize int `form:"page_size" binding:"omitempty,min=1,max=100"`
}

func (p *Pagination) Defaults() {
	if p.Page == 0 {
		p.Page = 1
	}
	if p.PageSize == 0 {
		p.PageSize = 20
	}
}

func NormalizeEmail(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(value)
	if err != nil || address.Address != value || !strings.Contains(value, "@") {
		return "", errors.New("a valid email address is required")
	}
	return value, nil
}

func Trim(value string) string    { return strings.TrimSpace(value) }
func ValidUUID(value string) bool { return uuidPattern.MatchString(value) }

func ValidEnum(value string, allowed ...string) bool {
	for _, candidate := range allowed {
		if value == candidate {
			return true
		}
	}
	return false
}

func BindJSON(c *gin.Context, destination any) *apperror.Error {
	if err := c.ShouldBindJSON(destination); err != nil {
		return bindingError(err, destination)
	}
	return nil
}

func BindQuery(c *gin.Context, destination any) *apperror.Error {
	if err := c.ShouldBindQuery(destination); err != nil {
		return bindingError(err, destination)
	}
	return nil
}

func bindingError(err error, destination any) *apperror.Error {
	fields := map[string][]string{}
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		for _, item := range validationErrors {
			name := jsonFieldName(destination, item.StructField())
			fields[name] = append(fields[name], messageFor(item))
		}
	} else {
		fields["body"] = []string{"The request body is invalid or malformed."}
	}
	return apperror.Validation(fields)
}

func jsonFieldName(destination any, field string) string {
	t := reflect.TypeOf(destination)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return strings.ToLower(field)
	}
	sf, ok := t.FieldByName(field)
	if !ok {
		return strings.ToLower(field)
	}
	for _, tag := range []string{"json", "form"} {
		if value := strings.Split(sf.Tag.Get(tag), ",")[0]; value != "" && value != "-" {
			return value
		}
	}
	return strings.ToLower(field)
}

func messageFor(field validator.FieldError) string {
	switch field.Tag() {
	case "required":
		return "This field is required."
	case "email":
		return "A valid email address is required."
	case "min":
		return fmt.Sprintf("The minimum allowed value or length is %s.", field.Param())
	case "max":
		return fmt.Sprintf("The maximum allowed value or length is %s.", field.Param())
	case "oneof":
		return "The selected value is invalid."
	default:
		return "The value is invalid."
	}
}

func PageMeta(page, pageSize, total int) map[string]any {
	pages := 0
	if pageSize > 0 {
		pages = (total + pageSize - 1) / pageSize
	}
	return map[string]any{
		"page": page, "page_size": pageSize, "total": total,
		"total_pages": pages, "has_next": page < pages,
	}
}

func ParseUUIDParam(c *gin.Context, name string) (string, *apperror.Error) {
	value := strings.TrimSpace(c.Param(name))
	if !ValidUUID(value) {
		return "", apperror.Validation(map[string][]string{name: {"A valid UUID is required."}})
	}
	return value, nil
}

func ParsePositiveInt(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, errors.New("must be a positive integer")
	}
	return parsed, nil
}
