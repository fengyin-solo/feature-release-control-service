package parser

import (
	"bytes"
	"featureflag/internal/model"
)

type Decoder struct{ buffer []byte }

func (d *Decoder) Decode(raw string) model.Payload {
	d.buffer = append(d.buffer[:0], raw...)
	parts := bytes.Split(d.buffer, []byte{':'})
	p := model.Payload{FlagKey: string(parts[0]), Raw: d.buffer}
	if len(parts) > 1 {
		for _, item := range bytes.Split(parts[1], []byte{','}) {
			p.Members = append(p.Members, string(item))
		}
	}
	return model.ClonePayload(p)
}
