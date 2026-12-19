package command

import (
	"errors"

	"github.com/yy003x/sn-cli/internal/domain/contract"
)

type invocationLimitError struct {
	message string
}

func (err *invocationLimitError) Error() string {
	if err == nil {
		return ""
	}
	return err.message
}

func typedBuildError(err error) error {
	if err == nil {
		return nil
	}
	var contractErr *contract.Error
	if errors.As(err, &contractErr) {
		return err
	}
	var limitErr *invocationLimitError
	if errors.As(err, &limitErr) {
		return &contract.Error{
			Code: contract.ErrorContextOverflow, Phase: contract.PhaseRequest,
			Message: limitErr.Error(),
		}
	}
	return &contract.Error{
		Code: contract.ErrorInvalidRequest, Phase: contract.PhaseProfile,
		Message: err.Error(),
	}
}

func typedDecodeError(err error) error {
	if err == nil {
		return nil
	}
	var contractErr *contract.Error
	if errors.As(err, &contractErr) {
		return err
	}
	return &contract.Error{
		Code:    contract.ErrorInvalidProviderResponse,
		Phase:   contract.PhaseTransport,
		Message: err.Error(),
	}
}
