package models

import "agrodrone/api/gen/users"

type Contractor struct {
	UserID           uint64
	Organization     users.OrganizationKind
	OrganizationName string
	OrganizationType users.OrganizationType
	INN              string
	KPP              string
	CodeOKPO         string
	AddressUR        string
	AddressFact      string
}
