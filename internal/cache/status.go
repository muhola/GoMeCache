package cache

type Status int

const (
	Stored    Status = iota // STORED
	NotStored               // NOT_STORED — add/replace/append/prepend refused
	Exists                  // EXISTS     — cas: item changed since last gets
	NotFound                // NOT_FOUND  — delete/cas/incr on a missing key
	Deleted                 // DELETED
)

func (s Status) String() string {
	switch s {
	case Stored:
		return "STORED"
	case NotStored:
		return "NOT_STORED"
	case Exists:
		return "EXSISTS"
	case NotFound:
		return "NOT_FOUND"
	case Deleted:
		return "DELETED"
	}
	return "UNKNOWN"y
}
