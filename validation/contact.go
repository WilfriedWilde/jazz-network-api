package validation

import (
	"context"
	"fmt"
	"jazz-network-api/model"
	"jazz-network-api/repository"
	"net/http"
	"strings"
)

func ValidateContactUpdate(ctx context.Context, con *repository.ContactRepository, userID int64, isAdmin bool, update model.ContactUpdate) error {
	var validationErr *model.ValidationError

	addFieldErr := func(field, message string) {
		if validationErr == nil {
			validationErr = &model.ValidationError{
				Status: http.StatusBadRequest,
				Code:   "validation_error",
			}
		}

		validationErr.Fields = append(validationErr.Fields, model.FieldError{
			Field:   field,
			Message: message,
		})
	}

	// either contacts email or name required
	hasEmail := func() bool {
		if update.Email != nil {
			return strings.TrimSpace(*update.Email) != ""
		} else {
			return false
		}
	}()
	hasName := func() bool {
		if update.FirstName != nil {
			return strings.TrimSpace(*update.FirstName) != ""
		} else if update.LastName != nil {
			return strings.TrimSpace(*update.LastName) != ""
		} else {
			return false
		}
	}()

	if !hasEmail && !hasName {
		addFieldErr("contacts", "each contact needs at least a name or an email")
	} else if hasEmail {

		// email valid format
		if !IsValidEmail(*update.Email) {
			addFieldErr("contacts email", "wrong format")
		}

		// email no duplicate
		exists, err := con.CheckEmail(ctx, con.DB, userID, isAdmin, *update.Email)
		if err != nil {
			return fmt.Errorf("check email duplicate: %w", err)
		}

		if exists {
			addFieldErr("contacts email", "duplicate")
		}
	}

	return nil
}
