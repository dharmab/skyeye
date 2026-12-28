package brevity

// CommitRequest is a COMMIT call. SkyEye does not respond to it.
type CommitRequest struct {
	Callsign string
}

func (r CommitRequest) String() string {
	return "COMMIT for " + r.Callsign
}
