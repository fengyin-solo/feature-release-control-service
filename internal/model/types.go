package model

type SnapshotFlag struct {
	Key     string            `json:"key"`
	Enabled bool              `json:"enabled"`
	Rules   map[string]string `json:"rules,omitempty"`
}

func CloneSnapshotFlag(in SnapshotFlag) SnapshotFlag {
	out := in
	out.Rules = make(map[string]string, len(in.Rules))
	for key, value := range in.Rules {
		out.Rules[key] = value
	}
	return out
}

type Payload struct {
	FlagKey string
	Members []string
	Raw     []byte
}

func ClonePayload(in Payload) Payload {
	out := in
	out.Members = append([]string(nil), in.Members...)
	out.Raw = in.Raw
	return out
}

type ReleaseState struct {
	Key     string
	Version int
	Status  string
}

type Plan struct {
	Key   string
	Steps []string
}
