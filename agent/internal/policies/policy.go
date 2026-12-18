package policies

import (
	"encoding/json/jsontext"
	"uuid"
)

type PolicyKind string

// TODO: declare in submodules.
const (
	PackagePolicy        PolicyKind = "Package"
	AuthenticationPolicy PolicyKind = "Authentication"
	NetworkPolicy        PolicyKind = "Network"
)

// Envelope is what the server sends as JSON
type Envelope struct {
	ID      uuid.UUID      `json:"id"`
	Kind    PolicyKind     `json:"kind"`
	Version int            `json:"version"` // perhaps replace with eg etag or similar
	Spec    jsontext.Value `json:"spec"`
}
