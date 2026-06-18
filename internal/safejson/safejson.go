package safejson

import (
	"encoding/json"
	"io"
)

type configDefault struct{}

var ConfigDefault configDefault

func Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

func MarshalIndent(v any, prefix string, indent string) ([]byte, error) {
	return json.MarshalIndent(v, prefix, indent)
}

func Unmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

func NewDecoder(r io.Reader) *json.Decoder {
	return json.NewDecoder(r)
}

func NewEncoder(w io.Writer) *json.Encoder {
	return json.NewEncoder(w)
}

func (configDefault) NewDecoder(r io.Reader) *json.Decoder {
	return json.NewDecoder(r)
}

func (configDefault) NewEncoder(w io.Writer) *json.Encoder {
	return json.NewEncoder(w)
}
