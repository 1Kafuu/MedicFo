package service

import (
	"context"
	"errors"
	"testing"

	"medicfo/app/model"
	"medicfo/helper"
)

func TestAppointmentServiceRejectsWrongRolesBeforeDependencies(t *testing.T) {
	svc := &AppointmentService{}
	ctx := context.Background()

	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "doctor cannot create",
			call: func() error {
				_, err := svc.Create(ctx, model.AuthUser{Role: "doctor"}, model.CreateAppointmentRequest{})
				return err
			},
		},
		{
			name: "doctor cannot cancel",
			call: func() error {
				_, err := svc.Cancel(ctx, model.AuthUser{Role: "doctor"}, 1)
				return err
			},
		},
		{
			name: "doctor cannot list own appointments",
			call: func() error {
				_, err := svc.ListMine(ctx, model.AuthUser{Role: "doctor", UserID: 1})
				return err
			},
		},
		{
			name: "patient cannot list staff appointments",
			call: func() error {
				_, err := svc.ListBySchedule(ctx, model.AuthUser{Role: "patient"}, nil, "2026-12-07")
				return err
			},
		},
		{
			name: "unknown role cannot update status",
			call: func() error {
				_, err := svc.UpdateStatus(ctx, model.AuthUser{Role: "unknown"}, 1, model.UpdateAppointmentStatusRequest{Status: model.AppointmentCheckedIn})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, helper.ErrForbidden) {
				t.Fatalf("error = %v, want %v", err, helper.ErrForbidden)
			}
		})
	}
}
