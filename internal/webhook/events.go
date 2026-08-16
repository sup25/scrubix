package webhook

// EventType is a closed set of webhook trigger events. Adding a new event
// means adding a constant here — never pass a raw string at the call site.
const (
	EventPIIDetected = "pii_detected"
)

var validEventTypes = map[string]bool{
	EventPIIDetected: true,
}

func IsValidEventType(t string) bool {
	return validEventTypes[t]
}
