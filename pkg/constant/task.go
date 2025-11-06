package constant

// Task Priority Constants
const (
	PRIORITY_LOW    = "LOW"
	PRIORITY_MEDIUM = "MEDIUM"
	PRIORITY_HIGH   = "HIGH"
)

// Task Status Constants
const (
	STATUS_TODO        = "TODO"
	STATUS_IN_PROGRESS = "IN_PROGRESS"
	STATUS_DONE        = "DONE"
	STATUS_BLOCKED     = "BLOCKED"
	STATUS_ARCHIVED    = "ARCHIVED"
)

// Valid Priority Values
var ValidPriorities = []string{
	PRIORITY_LOW,
	PRIORITY_MEDIUM,
	PRIORITY_HIGH,
}

// Valid Status Values
var ValidStatuses = []string{
	STATUS_TODO,
	STATUS_IN_PROGRESS,
	STATUS_DONE,
	STATUS_BLOCKED,
	STATUS_ARCHIVED,
}
