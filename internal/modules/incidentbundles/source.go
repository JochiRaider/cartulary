package incidentbundles

// Source port error mapping: a port's verdict becomes a bundle verification
// error, and any other error stays a fault.

import (
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/artifactport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
)

func verificationErrorFromPort(err error) error {
	if errors.Is(err, artifactport.ErrInvalid) {
		return &verificationError{ReasonCode: "malformed_manifest"}
	}
	var malformed *incidentportability.MalformedPayloadError
	if errors.As(err, &malformed) {
		return &verificationError{ReasonCode: "malformed_manifest"}
	}
	var verification *incidentportability.VerificationFailure
	if errors.As(err, &verification) {
		return &verificationError{ReasonCode: verification.ReasonCode}
	}
	var sourceFailure *sourceport.Failure
	if errors.As(err, &sourceFailure) {
		return &verificationError{
			ReasonCode:     "source_family_invalid",
			SourceFamilyID: sourceFailure.FamilyID(),
			InvariantID:    sourceFailure.InvariantID(),
		}
	}
	return err
}

func verificationErrorFromDeclaredPort(port sourceport.Port, err error) error {
	var sourceFailure *sourceport.Failure
	if !errors.As(err, &sourceFailure) {
		return verificationErrorFromPort(err)
	}
	descriptor := port.Descriptor()
	familyID, invariantID := sourceFailure.FamilyID(), sourceFailure.InvariantID()
	if familyID != descriptor.FamilyID {
		return errors.New("incident bundle source port returned an undeclared failure")
	}
	if declared := descriptor.DeclaredFailure(invariantID); errors.Is(declared, sourceport.ErrInvalidCatalog) {
		return errors.New("incident bundle source port returned an undeclared failure")
	}
	return &verificationError{
		ReasonCode:     "source_family_invalid",
		SourceFamilyID: descriptor.FamilyID,
		InvariantID:    invariantID,
	}
}
