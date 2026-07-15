package grpctransport

import (
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fieldViolation struct {
	field       string
	reason      string
	description string
}

func invalidArgument(message string, violations ...fieldViolation) error {
	st := status.New(codes.InvalidArgument, message)
	details := &errdetails.BadRequest{
		FieldViolations: make([]*errdetails.BadRequest_FieldViolation, 0, len(violations)),
	}
	for _, violation := range violations {
		details.FieldViolations = append(details.FieldViolations, &errdetails.BadRequest_FieldViolation{
			Field:       violation.field,
			Reason:      violation.reason,
			Description: violation.description,
		})
	}

	withDetails, err := st.WithDetails(details)
	if err != nil {
		return st.Err()
	}
	return withDetails.Err()
}

func errorWithReason(code codes.Code, message, reason string) error {
	st := status.New(code, message)
	withDetails, err := st.WithDetails(&errdetails.ErrorInfo{
		Reason: reason,
		Domain: "sso.notion-clone",
	})
	if err != nil {
		return st.Err()
	}
	return withDetails.Err()
}
