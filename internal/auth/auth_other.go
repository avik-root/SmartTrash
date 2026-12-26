//go:build !darwin && !linux && !windows

package auth

import "context"

func method() string { return "unavailable" }

func available() error { return ErrUnavailable }

func verify(context.Context, string, string, string) error { return ErrUnavailable }
