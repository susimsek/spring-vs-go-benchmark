package controller

import (
	"errors"
	"fmt"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
	"github.com/susimsek/todo-api/internal/dto"
	"github.com/susimsek/todo-api/internal/message"
)

func validationViolations(errs []error) []dto.APIViolation {
	var unexpected *dto.APIViolation
	titlePatternError := hasTitlePatternError(errs)
	violations := make([]dto.APIViolation, 0, len(errs))
	for _, err := range errs {
		detail := errorDetail(err)
		if detail == nil {
			continue
		}
		field := validationField(detail.Location)
		if ignoreTitleMinimumLength(titlePatternError, field, detail) {
			continue
		}
		// Wrong JSON types take priority over other validation errors.
		if invalidBodyType(detail) {
			return []dto.APIViolation{invalidViolation(field, "validation.invalid")}
		}
		if detail.Message == validation.MsgUnexpectedProperty {
			if unexpected == nil {
				violation := unknownFieldViolation(field)
				unexpected = &violation
			}
			continue
		}
		violations = append(violations, fieldViolation(field, detail))
	}
	if unexpected != nil {
		return []dto.APIViolation{*unexpected}
	}
	return violations
}

func hasTitlePatternError(errs []error) bool {
	for _, err := range errs {
		if isTitlePatternError(errorDetail(err)) {
			return true
		}
	}
	return false
}

func errorDetail(err error) *huma.ErrorDetail {
	var detailer huma.ErrorDetailer
	if !errors.As(err, &detailer) {
		return nil
	}
	return detailer.ErrorDetail()
}

func isTitlePatternError(detail *huma.ErrorDetail) bool {
	if detail == nil || detail.Location != titleLocation {
		return false
	}
	return detail.Message == fmt.Sprintf(validation.MsgExpectedMatchPattern, titlePattern) ||
		detail.Message == fmt.Sprintf(validation.MsgExpectedMatchPattern, patchTitlePattern)
}

func ignoreTitleMinimumLength(titlePatternError bool, field string, detail *huma.ErrorDetail) bool {
	return titlePatternError && field == "title" &&
		detail.Message == fmt.Sprintf(validation.MsgExpectedMinLength, 1)
}

func unknownFieldViolation(field string) dto.APIViolation {
	if field == "body" || field == "" {
		field = "request"
	}
	return invalidViolation(field, "validation.unknownField")
}

func fieldViolation(field string, detail *huma.ErrorDetail) dto.APIViolation {
	missingField := ""
	if field == "body" {
		missingField = requiredBodyField(detail.Message)
		field = missingField
		if field == "" {
			field = "request"
		}
	}
	code := violationCode(field, missingField, detail)
	key := validationMessageKey(field, detail)
	if field == "completed" && code == dto.ViolationCodeRequired {
		key = "validation.required"
	}
	return dto.APIViolation{Field: field, Code: code, Message: message.Text(key), MessageKey: key}
}

func invalidViolation(field, key string) dto.APIViolation {
	return dto.APIViolation{
		Field: field, Code: dto.ViolationCodeInvalidValue,
		Message: message.Text(key), MessageKey: key,
	}
}

func invalidBodyType(detail *huma.ErrorDetail) bool {
	if detail.Value == nil || !strings.HasPrefix(detail.Location, "body.") {
		return false
	}
	switch detail.Message {
	case validation.MsgExpectedBoolean, validation.MsgExpectedString,
		validation.MsgExpectedNumber, validation.MsgExpectedInteger,
		validation.MsgExpectedObject, validation.MsgExpectedArray:
		return true
	default:
		return false
	}
}

func validationMessageKey(field string, detail *huma.ErrorDetail) string {
	if strings.HasPrefix(detail.Message, "validation.") {
		return detail.Message
	}
	if field == "request" {
		return "validation.invalid"
	}
	if field == "title" && detail.Message == fmt.Sprintf(validation.MsgExpectedMaxLength, 200) {
		return "validation.maxLength200"
	}
	if field == "title" && hasNullCharacter(detail.Value) &&
		(detail.Message == fmt.Sprintf(validation.MsgExpectedMatchPattern, titlePattern) ||
			detail.Message == fmt.Sprintf(validation.MsgExpectedMatchPattern, patchTitlePattern)) {
		return "validation.noNullCharacter"
	}
	if detail.Message == fmt.Sprintf(validation.MsgExpectedMaxLength, 64) {
		return "validation.maxLength64"
	}
	return dto.ValidationMessageKey(field)
}

func hasNullCharacter(value any) bool {
	text, ok := value.(string)
	return ok && strings.IndexByte(text, 0) >= 0
}

func violationCode(field, missingField string, detail *huma.ErrorDetail) dto.ViolationCode {
	if field == "completed" {
		return completedViolationCode(field, missingField, detail)
	}
	if !isStringValidationField(field) {
		return dto.ViolationCodeInvalidValue
	}
	if field == "password" && passwordIsEmpty(missingField, detail) {
		return dto.ViolationCodeEmpty
	}
	if missingField != "" || nullString(detail) {
		return dto.ViolationCodeRequired
	}
	if invalidTitleValue(field, detail) {
		return dto.ViolationCodeInvalidValue
	}
	if field != "password" && isPatternValidationError(detail.Message) {
		return dto.ViolationCodeRequired
	}
	return dto.ViolationCodeInvalidValue
}

func completedViolationCode(field, missingField string, detail *huma.ErrorDetail) dto.ViolationCode {
	missing := missingField == field && missingField != ""
	null := detail.Location == "body.completed" && detail.Value == nil && detail.Message == validation.MsgExpectedBoolean
	if missing || null {
		return dto.ViolationCodeRequired
	}
	return dto.ViolationCodeInvalidValue
}

func isStringValidationField(field string) bool {
	return field == "username" || field == "password" || field == "title"
}

func passwordIsEmpty(missingField string, detail *huma.ErrorDetail) bool {
	return missingField != "" || nullString(detail) ||
		detail.Message == fmt.Sprintf(validation.MsgExpectedMinLength, 1)
}

func nullString(detail *huma.ErrorDetail) bool {
	return detail.Value == nil && detail.Message == validation.MsgExpectedString
}

func invalidTitleValue(field string, detail *huma.ErrorDetail) bool {
	if field != "title" {
		return false
	}
	return detail.Message == fmt.Sprintf(validation.MsgExpectedMatchPattern, patchTitlePattern) ||
		hasNullCharacter(detail.Value)
}

func isPatternValidationError(message string) bool {
	patternPrefix, _, _ := strings.Cut(validation.MsgExpectedMatchPattern, "%s")
	return strings.HasPrefix(message, patternPrefix)
}

func requiredBodyField(message string) string {
	// Huma attaches required-property errors to body and embeds the property name
	// in its message, so recover that name only for this validation failure.
	prefix, suffix, ok := strings.Cut(validation.MsgExpectedRequiredProperty, "%s")
	if !ok {
		return ""
	}
	field, ok := strings.CutPrefix(message, prefix)
	if !ok {
		return ""
	}
	field, ok = strings.CutSuffix(field, suffix)
	if !ok {
		return ""
	}
	return field
}

func validationField(location string) string {
	return strings.TrimPrefix(
		strings.TrimPrefix(
			strings.TrimPrefix(location, "body."),
			"query."),
		"path.")
}
