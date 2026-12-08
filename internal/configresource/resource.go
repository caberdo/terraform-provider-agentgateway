package configresource

import (
	"encoding/json"
	"time"
)

// Source says where the gateway answered a resource from. Since agentgateway
// v1.8 a list returns both the resources stored in the database and the ones
// the config file defines, each tagged with its source; older releases omit
// the field and only listed database-backed resources (and, for the kinds
// other than the settings singletons, the file ones).
type Source string

const (
	// SourceDatabase is a resource stored by the gateway, which is the only
	// kind Terraform can manage in hybrid mode.
	SourceDatabase Source = "database"
	// SourceFile is a resource the gateway's config file defines.
	SourceFile Source = "file"
)

// IsFile reports whether the gateway answered from its config file. An empty
// source means an older gateway that did not distinguish the two, so it is
// treated as database-backed.
func (s Source) IsFile() bool { return s == SourceFile }

// Resource is a config resource as stored by the agentgateway API. The JSON
// tags are the API envelope (spec §5.2), so this type is the one wire shape
// shared by the client, the protocol fake and any other consumer. The tags are
// spelled explicitly rather than relying on encoding/json's case-insensitive
// field fallback, so a wire-format change fails loudly instead of silently
// zeroing a field.
type Resource struct {
	Kind      Kind            `json:"kind"`
	ID        string          `json:"id"`
	Value     json.RawMessage `json:"value"`
	Source    Source          `json:"source,omitempty"`
	Revision  int64           `json:"revision"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}
