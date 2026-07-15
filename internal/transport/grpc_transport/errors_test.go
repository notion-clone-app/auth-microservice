package grpctransport

import (
	"testing"

	ssov1 "github.com/notion-clone-app/protos/gen/go/proto/sso"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestValidateRegisterRequestReturnsAllFieldViolations(t *testing.T) {
	err := validateRegisterRequest(&ssov1.RegisterRequest{})
	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected a gRPC status error")
	}
	if st.Code() != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %s", st.Code())
	}

	details := st.Details()
	if len(details) != 1 {
		t.Fatalf("expected one BadRequest detail, got %d", len(details))
	}
	badRequest, ok := details[0].(*errdetails.BadRequest)
	if !ok {
		t.Fatalf("expected BadRequest detail, got %T", details[0])
	}
	if len(badRequest.FieldViolations) != 3 {
		t.Fatalf("expected three field violations, got %d", len(badRequest.FieldViolations))
	}
	if badRequest.FieldViolations[0].Reason != "REQUIRED" {
		t.Fatalf("expected stable REQUIRED reason, got %q", badRequest.FieldViolations[0].Reason)
	}
}

func TestErrorWithReasonReturnsStableMachineCode(t *testing.T) {
	err := errorWithReason(codes.AlreadyExists, "user already exists", "USER_ALREADY_EXISTS")
	st := status.Convert(err)

	details := st.Details()
	if len(details) != 1 {
		t.Fatalf("expected one ErrorInfo detail, got %d", len(details))
	}
	info, ok := details[0].(*errdetails.ErrorInfo)
	if !ok || info.Reason != "USER_ALREADY_EXISTS" {
		t.Fatalf("unexpected error details: %#v", details[0])
	}
}
