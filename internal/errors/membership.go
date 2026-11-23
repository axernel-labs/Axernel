package errors

const CodeLastOrganisationAdmin Code = "last_organisation_admin"

func LastOrganisationAdmin() *Error {
	return &Error{Code: CodeLastOrganisationAdmin, Message: "An organisation must keep at least one admin."}
}
