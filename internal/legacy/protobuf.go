package legacy

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/google/pprof/profile"
)

// Protobuf converts from pprof's protobuf to folded text format.
type Protobuf struct {
	// SampleTypes causes the text output to begin with a header line listing
	// the sample types found in the profile. This is a custom extension to the
	// folded text format.
	SampleTypes bool
	// LineNumbers causes the text output to include line numbers for each frame
	LineNumbers bool
	// SampleIndex select values matches the sample type for folded text.
	// If specified, override SampleTypes
	SampleIndex string
}

type sampleValueFunc func([]int64) int64

func valueExtractor(ix int) sampleValueFunc {
	return func(v []int64) int64 {
		return v[ix]
	}
}

// Convert marshals the given protobuf profile into folded text format.
func (p Protobuf) Convert(protobuf *profile.Profile, text io.Writer) error {
	var valueFn sampleValueFunc
	w := bufio.NewWriter(text)

	var sampleTypes []string
	for idx, sampleType := range protobuf.SampleType {
		if p.SampleTypes {
			sampleTypes = append(sampleTypes, sampleType.Type+"/"+sampleType.Unit)
		}
		if p.SampleIndex == sampleType.Type {
			valueFn = valueExtractor(idx)
		}
	}
	if p.SampleIndex != "" && valueFn == nil {
		return fmt.Errorf("unknown sample index: %s", p.SampleIndex)
	}
	if p.SampleTypes && valueFn == nil {
		w.WriteString(strings.Join(sampleTypes, " ") + "\n")
	}
	if err := protobuf.Aggregate(true, true, false, p.LineNumbers, false, false); err != nil {
		return err
	}
	protobuf = protobuf.Compact()
	sort.Slice(protobuf.Sample, func(i, j int) bool {
		return protobuf.Sample[i].Value[0] > protobuf.Sample[j].Value[0]
	})
	for _, sample := range protobuf.Sample {
		var frames []string
		for i := range sample.Location {
			loc := sample.Location[len(sample.Location)-i-1]
			for j := range loc.Line {
				line := loc.Line[len(loc.Line)-j-1]
				name := line.Function.Name
				if p.LineNumbers {
					name = name + ":" + strconv.FormatInt(line.Line, 10)
				}
				frames = append(frames, name)
			}
		}
		var values []string
		if valueFn != nil {
			value := valueFn(sample.Value)
			values = append(values, fmt.Sprintf("%d", value))
		} else {
			for _, val := range sample.Value {
				values = append(values, fmt.Sprintf("%d", val))
				if !p.SampleTypes {
					break
				}
			}
		}

		fmt.Fprintf(
			w,
			"%s %s\n",
			strings.Join(frames, ";"),
			strings.Join(values, " "),
		)
	}
	return w.Flush()
}
