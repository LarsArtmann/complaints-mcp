package domain

import (
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
	brandid "github.com/larsartmann/go-branded-id"
)

// ComplaintIDField is the field name of complaint identifiers in errors.
const ComplaintIDField = "complaint id"

// exampleComplaintID is a valid identifier, shown in the validation rule.
const exampleComplaintID = "0190f0aa-7c2b-7cc0-8f3a-2b1d5e6c9a10"

// idRule is the validation rule text of ComplaintID.
func idRule() string {
	return "must be a canonical UUID, for example " + exampleComplaintID
}

// ComplaintBrand brands complaint identifiers. The brand has no name on
// purpose, so that the String method of ComplaintID returns the bare UUID.
// brandid-lint:ignore(BD001) a named brand would change every stored id and file name to "Complaint:<uuid>"
type ComplaintBrand struct{}

// ComplaintID uniquely identifies a complaint. Values are UUIDv7, so lexical
// order follows creation order.
type ComplaintID = brandid.ID[ComplaintBrand, string]

// NewComplaintID generates a new time ordered complaint identifier.
func NewComplaintID() (ComplaintID, error) {
	value, err := uuid.NewV7()
	if err != nil {
		return brandid.NewID[ComplaintBrand](""), errors.Wrap(err, "generate complaint id")
	}

	return ParseComplaintID(value.String())
}

// ParseComplaintID validates a canonical UUID string and brands it.
func ParseComplaintID(raw string) (ComplaintID, error) {
	value, err := uuid.Parse(raw)
	if err != nil || value == uuid.Nil || value.String() != raw {
		return brandid.NewID[ComplaintBrand](""), &ValidationError{
			Field: ComplaintIDField,
			Value: raw,
			Rule:  idRule(),
		}
	}

	return brandid.NewID[ComplaintBrand](raw), nil
}
