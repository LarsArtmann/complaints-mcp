package delivery

import (
	"fmt"

	"github.com/cockroachdb/errors"

	"github.com/larsartmann/complaints-mcp/internal/domain"
	"github.com/larsartmann/complaints-mcp/internal/repo"
)

// userError carries a message that is already written for the model.
type userError struct {
	message string
}

// Error implements the error interface.
func (e *userError) Error() string {
	return e.message
}

func explain(tool, id string, err error) error {
	var (
		validation *domain.ValidationError
		notOpen    *domain.NotOpenError
		written    *userError
	)

	switch {
	case errors.As(err, &written):
		return written
	case errors.As(err, &validation):
		return errors.Newf("invalid argument: %v. Correct it and call %s again.", err, tool)
	case errors.As(err, &notOpen):
		return errors.Newf(
			"complaint %s is already %s. Only open complaints can be resolved; "+
				"call %s with status=open to see them.",
			notOpen.ID,
			notOpen.Status,
			toolList,
		)
	case errors.Is(err, repo.ErrNotFound):
		return errors.Newf("no complaint has the id %s. Call %s to see the stored ids.", id, toolList)
	default:
		return errors.Wrapf(err, "the complaint store failed")
	}
}

func unknownProject(dir string, cause error) error {
	return &userError{message: fmt.Sprintf(
		"could not detect a project from the directory %q: %v. "+
			"Pass the argument project explicitly, for example \"owner/repo\", and call %s again.",
		dir,
		cause,
		toolFile,
	)}
}

func filedMessage(complaint domain.Complaint, folded bool) string {
	if folded {
		return fmt.Sprintf(
			"Folded into the existing complaint %s, which was reported %d times now.",
			complaint.ID,
			complaint.Occurrences,
		)
	}

	return fmt.Sprintf("Filed as complaint %s.", complaint.ID)
}

func resolvedMessage(complaint domain.Complaint) string {
	return fmt.Sprintf("Complaint %s is %s.", complaint.ID, complaint.Status)
}
