package cmd

// beadCategory resolves a bead's category from its type and labels.
// Labels take priority over issue_type to support the label-based approach.
// Returns "epic", "convoy", or "task".
//
// Labels recognized:
//   - "gt:epic"   → epic (container, not directly slingable)
//   - "gt:convoy" → convoy (tracked work batch)
//
// Falls back to issue_type for backward compatibility with beads that
// predate label-based categorization.
func beadCategory(issueType string, labels []string) string {
	for _, label := range labels {
		switch label {
		case "gt:epic":
			return "epic"
		case "gt:convoy":
			return "convoy"
		}
	}
	switch issueType {
	case "epic":
		return "epic"
	case "convoy":
		return "convoy"
	default:
		return "task"
	}
}

// isConvoyBead reports whether a bead is a convoy, checking labels first,
// then falling back to issue_type.
func isConvoyBead(issueType string, labels []string) bool {
	return beadCategory(issueType, labels) == "convoy"
}

// isEpicBead reports whether a bead is an epic, checking labels first,
// then falling back to issue_type.
func isEpicBead(issueType string, labels []string) bool {
	return beadCategory(issueType, labels) == "epic"
}

// nonSlingableLabels contains labels that mark a bead as non-slingable.
// These correspond to container or infrastructure bead types.
var nonSlingableLabels = map[string]bool{
	"gt:epic":   true,
	"gt:convoy": true,
}

// isSlingableBeadLabels reports whether a bead is slingable based on its
// labels and issue_type. Complements convoyops.IsSlingableType by adding
// label-based detection. Unknown or empty types default to slingable.
func isSlingableBeadLabels(issueType string, labels []string) bool {
	for _, label := range labels {
		if nonSlingableLabels[label] {
			return false
		}
	}
	// Delegate to type-based check for backward compatibility.
	// Epic and convoy are handled via labels above; remaining non-slingable
	// types (decision, message, event, agent, etc.) are still caught here.
	switch issueType {
	case "epic", "convoy":
		return false
	case "task", "bug", "feature", "chore", "":
		return true
	default:
		return true // Unknown types are slingable by default
	}
}
