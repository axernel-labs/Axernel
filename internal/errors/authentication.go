package errors

const (
	CodeOAuthStateInvalid    Code = "oauth_state_invalid"
	CodeOAuthStateExpired    Code = "oauth_state_expired"
	CodeOAuthProviderFailed  Code = "oauth_provider_failed"
	CodeOAuthEmailUnverified Code = "oauth_email_unverified"
	CodeAccountExists        Code = "account_exists"
	CodeSignupDisabled       Code = "signup_disabled"
)

func OAuthStateInvalid() *Error {
	return &Error{Code: CodeOAuthStateInvalid, Message: "Sign-in request is invalid."}
}

func OAuthStateExpired() *Error {
	return &Error{Code: CodeOAuthStateExpired, Message: "Sign-in took too long. Please try again."}
}

func OAuthProviderFailed(cause error) *Error {
	return &Error{Code: CodeOAuthProviderFailed, Message: "Sign-in provider request failed.", Cause: cause}
}

func OAuthEmailUnverified() *Error {
	return &Error{Code: CodeOAuthEmailUnverified, Message: "Sign-in provider account has no verified primary email."}
}

func AccountExists() *Error {
	return &Error{Code: CodeAccountExists, Message: "An account with this email already exists. Sign in with your password."}
}

func SignupDisabled() *Error {
	return &Error{Code: CodeSignupDisabled, Message: "Signup is disabled."}
}
