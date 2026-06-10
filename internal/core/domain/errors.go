package domain

import "errors"

var ErrTournamentNotFound = errors.New("tournament not found")

var ErrInvalidInput = errors.New("invalid input")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrUnauthorized = errors.New("unauthorized")
var ErrForbidden = errors.New("forbidden")
var ErrUserAlreadyExists = errors.New("user already exists")
var ErrUserNotFound = errors.New("user not found")

var ErrPoolNotFound = errors.New("pool not found")
var ErrPoolInviteCodeAlreadyExists = errors.New("pool invite code already exists")
var ErrPaymentRequired = errors.New("payment required")
var ErrPredictionSettingsLocked = errors.New("prediction settings locked")

var ErrMatchNotFound = errors.New("match not found")
var ErrPredictionClosed = errors.New("prediction closed")
var ErrPredictionStillOpen = errors.New("prediction still open")
