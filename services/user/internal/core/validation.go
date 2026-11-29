package core

import (
	"strings"
	"unicode/utf8"
)

func validateText(
	field string,
	value string,
	maxLength int,
) (string, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return "", &ValidationError{
			Field:   field,
			Message: "is required",
		}
	}

	if utf8.RuneCountInString(value) > maxLength {
		return "", &ValidationError{
			Field:   field,
			Message: "is too long",
		}
	}

	return value, nil
}

func validateOptionalText(
	field string,
	value *string,
	maxLength int,
) error {
	if value == nil {
		return nil
	}

	normalized := strings.TrimSpace(*value)

	if utf8.RuneCountInString(normalized) > maxLength {
		return &ValidationError{
			Field:   field,
			Message: "is too long",
		}
	}

	*value = normalized

	return nil
}

func validateCreateUser(payload *CreateUserPayload) error {
	phone, err := validateText(
		"phone_number",
		payload.PhoneNumber,
		50,
	)
	if err != nil {
		return err
	}

	fullName, err := validateText(
		"full_name",
		payload.FullName,
		50,
	)
	if err != nil {
		return err
	}

	payload.PhoneNumber = phone
	payload.FullName = fullName

	return nil
}

func validateUpdateUser(
	payload UpdateUserPayload,
) (UpdateUserPayload, error) {
	if payload.PhoneNumber == nil &&
		payload.FullName == nil &&
		payload.Address == nil {
		return payload, ErrNoFieldsToUpdate
	}

	if payload.PhoneNumber != nil {
		phone, err := validateText(
			"phone_number",
			*payload.PhoneNumber,
			50,
		)
		if err != nil {
			return payload, err
		}

		payload.PhoneNumber = &phone
	}

	if payload.FullName != nil {
		fullName, err := validateText(
			"full_name",
			*payload.FullName,
			50,
		)
		if err != nil {
			return payload, err
		}

		payload.FullName = &fullName
	}

	if err := validateOptionalText(
		"address",
		payload.Address,
		100,
	); err != nil {
		return payload, err
	}

	return payload, nil
}
