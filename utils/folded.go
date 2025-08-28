package utils

import (
	"bytes"
	"context"
	"io"

	"github.com/felixge/pprofutils/v2/internal/legacy"
	"github.com/google/pprof/profile"
)

type Folded struct {
	Input       []byte
	Output      io.Writer
	Headers     bool
	LineNumbers bool
	// SampleIndex can be used to select value to be used for folded format when
	// a profile has multiple sample types i.e. heap profile
	SampleIndex string
}

func (f *Folded) Execute(ctx context.Context) error {
	prof, err := profile.ParseData(f.Input)
	if err == nil {
		p := legacy.Protobuf{
			SampleTypes: f.Headers,
			LineNumbers: f.LineNumbers,
			SampleIndex: f.SampleIndex,
		}
		return p.Convert(prof, f.Output)
	}

	// Invalid pprof, assume it's folded text.
	t := &legacy.Text{}
	prof, err = t.Convert(bytes.NewReader(f.Input))
	if err != nil {
		return err
	}
	return prof.Write(f.Output)
}
