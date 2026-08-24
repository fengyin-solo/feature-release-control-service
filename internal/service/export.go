package service

import (
	"featureflag/internal/cache"
	"featureflag/internal/model"
	"featureflag/internal/parser"
)

type ExportService struct {
	Decoder *parser.Decoder
	Cache   *cache.PayloadCache
}

func (s *ExportService) Submit(raw string, gate <-chan struct{}) <-chan model.Payload {
	payload := s.Decoder.Decode(raw)
	s.Cache.Put(payload)
	snapshot := model.ClonePayload(payload)
	out := make(chan model.Payload, 1)
	go func() { <-gate; out <- snapshot; close(out) }()
	return out
}
