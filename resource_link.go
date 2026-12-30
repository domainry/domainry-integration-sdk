package integrationsdk

import (
	"errors"
	"regexp"
	"strings"
)

// ResourceLinkOperation is reserved for a committed host outbox message.
// It must never be dispatched to a provider.
const ResourceLinkOperation = "integration.resource_link"

type ResourceLink struct {
	Object     string `json:"object"`
	Record     string `json:"record"`
	Kind       string `json:"kind"`
	External   string `json:"external"`
	ParentKind string `json:"parent_kind,omitempty"`
	Parent     string `json:"parent,omitempty"`
	Source     string `json:"source"`
	Actor      string `json:"actor"`
	Release    bool   `json:"release,omitempty"`
}

var resourceKind = regexp.MustCompile("^[a-z][a-z0-9_]{0,62}$")

func (r ResourceLink) Validate() error {
	if !resourceKind.MatchString(r.Kind) || !resourceKind.MatchString(r.Object) || (r.ParentKind == "") != (r.Parent == "") || r.Parent != "" && (!resourceKind.MatchString(r.ParentKind) || len(r.Parent) > 255 || strings.TrimSpace(r.Parent) != r.Parent || r.Kind == r.ParentKind && r.External == r.Parent) {
		return errors.New("invalid resource relationship")
	}
	for _, s := range []string{r.Record, r.External, r.Source, r.Actor} {
		if s == "" || len(s) > 255 || strings.TrimSpace(s) != s || strings.ContainsAny(s, "\x00\r\n") {
			return errors.New("invalid resource identity")
		}
	}
	return nil
}
