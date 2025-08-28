package legacy

import (
	"bytes"
	"io/ioutil"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/pprof/profile"
	"github.com/matryer/is"
)

func TestProtobufConvert(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		is := is.New(t)
		data, err := ioutil.ReadFile(filepath.Join("test-fixtures", "pprof.samples.cpu.001.pb.gz"))
		is.NoErr(err)

		proto, err := profile.Parse(bytes.NewReader(data))
		is.NoErr(err)

		out := bytes.Buffer{}
		is.NoErr(Protobuf{}.Convert(proto, &out))
		want := strings.TrimSpace(`
golang.org/x/sync/errgroup.(*Group).Go.func1;main.run.func2;main.computeSum 19
runtime.mcall;runtime.park_m;runtime.resetForSleep;runtime.resettimer;runtime.modtimer;runtime.wakeNetPoller;runtime.netpollBreak;runtime.write;runtime.write1 7
golang.org/x/sync/errgroup.(*Group).Go.func1;main.run.func2;main.computeSum;runtime.asyncPreempt 5
runtime.mstart;runtime.mstart1;runtime.sysmon;runtime.usleep 3
runtime.mcall;runtime.park_m;runtime.schedule;runtime.findrunnable;runtime.stopm;runtime.notesleep;runtime.semasleep;runtime.pthread_cond_wait 2
runtime.mcall;runtime.gopreempt_m;runtime.goschedImpl;runtime.schedule;runtime.findrunnable;runtime.stopm;runtime.notesleep;runtime.semasleep;runtime.pthread_cond_wait 1
runtime.mcall;runtime.park_m;runtime.schedule;runtime.findrunnable;runtime.checkTimers;runtime.nanotime;runtime.nanotime1 1
`) + "\n"
		is.Equal(out.String(), want)
	})

	t.Run("different lines per function", func(t *testing.T) {
		is := is.New(t)
		data, err := ioutil.ReadFile(filepath.Join("test-fixtures", "pprof.lines.pb.gz"))
		is.NoErr(err)

		proto, err := profile.Parse(bytes.NewReader(data))
		is.NoErr(err)

		out := bytes.Buffer{}
		is.NoErr(Protobuf{}.Convert(proto, &out))
		want := strings.TrimSpace(`
main.run.func1;main.threadKind.Run;main.goGo1;main.goHog 85
main.run.func1;main.threadKind.Run;main.goGo2;main.goHog 78
main.run.func1;main.threadKind.Run;main.goGo3;main.goHog 72
main.run.func1;main.threadKind.Run;main.goGo0;main.goHog 72
main.run.func1;main.threadKind.Run;main.goGo0;main.goHog;runtime.asyncPreempt 1
`) + "\n"
		is.Equal(out.String(), want)
	})

	t.Run("line numbers in output", func(t *testing.T) {
		is := is.New(t)
		data, err := ioutil.ReadFile(filepath.Join("test-fixtures", "pprof.lines.pb.gz"))
		is.NoErr(err)

		proto, err := profile.Parse(bytes.NewReader(data))
		is.NoErr(err)

		out := bytes.Buffer{}
		is.NoErr(Protobuf{LineNumbers: true}.Convert(proto, &out))
		want := strings.TrimSpace(`
main.run.func1:62;main.threadKind.Run:96;main.goGo1:106;main.goHog:128 85
main.run.func1:62;main.threadKind.Run:96;main.goGo2:109;main.goHog:128 78
main.run.func1:62;main.threadKind.Run:96;main.goGo3:112;main.goHog:128 72
main.run.func1:62;main.threadKind.Run:96;main.goGo0:103;main.goHog:128 72
main.run.func1:62;main.threadKind.Run:96;main.goGo0:103;main.goHog:128;runtime.asyncPreempt:8 1
`) + "\n"
		is.Equal(out.String(), want)
	})

	t.Run("use sample index", func(t *testing.T) {
		is := is.New(t)
		data, err := ioutil.ReadFile(filepath.Join("test-fixtures", "pprof.caddy.gz"))
		is.NoErr(err)

		proto, err := profile.Parse(bytes.NewReader(data))
		is.NoErr(err)

		out := bytes.Buffer{}
		is.NoErr(Protobuf{SampleIndex: "inuse_space"}.Convert(proto, &out))
		want := strings.TrimSpace(`
os/exec.(*Cmd).Start.func2;os/exec.(*Cmd).writerDescriptor.func1;io.Copy;io.copyBuffer;os.(*File).WriteTo;os.genericWriteTo 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/urfave/cli.init 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/lexers.init;github.com/alecthomas/chroma/v2/lexers.init.func1;github.com/alecthomas/chroma/v2.(*LexerRegistry).Register;strings.ToLower;strings.(*Builder).Grow;strings.(*Builder).grow 524296
runtime.main;runtime.doInit;runtime.doInit1;golang.org/x/crypto/x509roots/fallback.init;golang.org/x/crypto/x509roots/fallback.mustParse;crypto/x509.ParseCertificate;crypto/x509.parseCertificate;encoding/asn1.ObjectIdentifier.String;strings.(*Builder).Grow;strings.(*Builder).grow 524304
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/styles.init;github.com/alecthomas/chroma/v2/styles.init.func1;github.com/alecthomas/chroma/v2.NewXMLStyle;encoding/xml.(*Decoder).Decode;encoding/xml.(*Decoder).DecodeElement;encoding/xml.(*Decoder).unmarshal;encoding/xml.(*Decoder).unmarshalInterface;github.com/alecthomas/chroma/v2.(*Style).UnmarshalXML;encoding/xml.(*Decoder).Token 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/styles.init;github.com/alecthomas/chroma/v2/styles.init.func1;github.com/alecthomas/chroma/v2.NewXMLStyle;encoding/xml.(*Decoder).Decode;encoding/xml.(*Decoder).DecodeElement;encoding/xml.(*Decoder).unmarshal;encoding/xml.(*Decoder).unmarshalInterface;github.com/alecthomas/chroma/v2.(*Style).UnmarshalXML;encoding/xml.(*Decoder).Token;encoding/xml.(*Decoder).rawToken 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/styles.init;github.com/alecthomas/chroma/v2/styles.init.func1;github.com/alecthomas/chroma/v2.NewXMLStyle;encoding/xml.(*Decoder).Decode;encoding/xml.(*Decoder).DecodeElement;encoding/xml.(*Decoder).unmarshal;encoding/xml.(*Decoder).unmarshalInterface;github.com/alecthomas/chroma/v2.(*Style).UnmarshalXML;encoding/xml.(*Decoder).Token;encoding/xml.(*Decoder).rawToken 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/lexers.init;github.com/alecthomas/chroma/v2/lexers.init.func1;github.com/alecthomas/chroma/v2.MustNewXMLLexer;github.com/alecthomas/chroma/v2.NewXMLLexer;github.com/alecthomas/chroma/v2.fastUnmarshalConfig;encoding/xml.(*Decoder).DecodeElement;encoding/xml.(*Decoder).unmarshal 0
runtime.main;runtime.doInit;runtime.doInit1;golang.org/x/crypto/x509roots/fallback.init;golang.org/x/crypto/x509roots/fallback.mustParse;crypto/x509.ParseCertificate;crypto/x509.parseCertificate 524344
runtime.mcall;runtime.park_m;runtime.schedule;runtime.resetspinning;runtime.wakep;runtime.startm;runtime.newm;runtime.allocm 1575937
runtime.main;runtime.doInit;runtime.doInit1;golang.org/x/sys/cpu.init.0;golang.org/x/sys/cpu.initOptions 524736
runtime.mstart;runtime.mstart0;runtime.mstart1;runtime.schedule;runtime.resetspinning;runtime.wakep;runtime.startm;runtime.newm;runtime.allocm 1050625
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/lexers.init;github.com/alecthomas/chroma/v2.TypeRemappingLexer 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/styles.init;github.com/alecthomas/chroma/v2/styles.init.func1;github.com/alecthomas/chroma/v2.NewXMLStyle;encoding/xml.(*Decoder).Decode;encoding/xml.(*Decoder).DecodeElement;encoding/xml.(*Decoder).unmarshal;encoding/xml.(*Decoder).unmarshalInterface;github.com/alecthomas/chroma/v2.(*Style).UnmarshalXML 525184
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/lexers.init;github.com/alecthomas/chroma/v2/lexers.init.func1;github.com/alecthomas/chroma/v2.MustNewXMLLexer;github.com/alecthomas/chroma/v2.NewXMLLexer;github.com/alecthomas/chroma/v2.fastUnmarshalConfig;encoding/xml.NewDecoder;encoding/xml.(*Decoder).switchToReader;bufio.NewReader;bufio.NewReaderSize 0
runtime.morestack;runtime.newstack;runtime.gopreempt_m;runtime.goschedImpl;runtime.schedule;runtime.stoplockedm;runtime.handoffp;runtime.startm;runtime.newm;runtime.allocm 525312
runtime.main;runtime.doInit;runtime.doInit1;github.com/slackhq/nebula/cert.init 525312
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/styles.init;github.com/alecthomas/chroma/v2/styles.init.func1;github.com/alecthomas/chroma/v2.NewXMLStyle;encoding/xml.NewDecoder;encoding/xml.(*Decoder).switchToReader;bufio.NewReader;bufio.NewReaderSize 0
runtime.main;runtime.doInit;runtime.doInit1;google.golang.org/protobuf/types/descriptorpb.init 530455
runtime.main;runtime.doInit;runtime.doInit1;encoding/xml.init;encoding/xml.map.init.0 533557
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/lexers.init;github.com/alecthomas/chroma/v2/lexers.init.func1;github.com/alecthomas/chroma/v2.(*LexerRegistry).Register 545034
`) + "\n"
		is.Equal(out.String(), want)

		out = bytes.Buffer{}
		is.NoErr(Protobuf{SampleIndex: "inuse_objects"}.Convert(proto, &out))
		print(out.String())
		wantObjects := strings.TrimSpace(`
os/exec.(*Cmd).Start.func2;os/exec.(*Cmd).writerDescriptor.func1;io.Copy;io.copyBuffer;os.(*File).WriteTo;os.genericWriteTo 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/urfave/cli.init 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/lexers.init;github.com/alecthomas/chroma/v2/lexers.init.func1;github.com/alecthomas/chroma/v2.(*LexerRegistry).Register;strings.ToLower;strings.(*Builder).Grow;strings.(*Builder).grow 32768
runtime.main;runtime.doInit;runtime.doInit1;golang.org/x/crypto/x509roots/fallback.init;golang.org/x/crypto/x509roots/fallback.mustParse;crypto/x509.ParseCertificate;crypto/x509.parseCertificate;encoding/asn1.ObjectIdentifier.String;strings.(*Builder).Grow;strings.(*Builder).grow 16384
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/styles.init;github.com/alecthomas/chroma/v2/styles.init.func1;github.com/alecthomas/chroma/v2.NewXMLStyle;encoding/xml.(*Decoder).Decode;encoding/xml.(*Decoder).DecodeElement;encoding/xml.(*Decoder).unmarshal;encoding/xml.(*Decoder).unmarshalInterface;github.com/alecthomas/chroma/v2.(*Style).UnmarshalXML;encoding/xml.(*Decoder).Token 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/styles.init;github.com/alecthomas/chroma/v2/styles.init.func1;github.com/alecthomas/chroma/v2.NewXMLStyle;encoding/xml.(*Decoder).Decode;encoding/xml.(*Decoder).DecodeElement;encoding/xml.(*Decoder).unmarshal;encoding/xml.(*Decoder).unmarshalInterface;github.com/alecthomas/chroma/v2.(*Style).UnmarshalXML;encoding/xml.(*Decoder).Token;encoding/xml.(*Decoder).rawToken 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/styles.init;github.com/alecthomas/chroma/v2/styles.init.func1;github.com/alecthomas/chroma/v2.NewXMLStyle;encoding/xml.(*Decoder).Decode;encoding/xml.(*Decoder).DecodeElement;encoding/xml.(*Decoder).unmarshal;encoding/xml.(*Decoder).unmarshalInterface;github.com/alecthomas/chroma/v2.(*Style).UnmarshalXML;encoding/xml.(*Decoder).Token;encoding/xml.(*Decoder).rawToken 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/lexers.init;github.com/alecthomas/chroma/v2/lexers.init.func1;github.com/alecthomas/chroma/v2.MustNewXMLLexer;github.com/alecthomas/chroma/v2.NewXMLLexer;github.com/alecthomas/chroma/v2.fastUnmarshalConfig;encoding/xml.(*Decoder).DecodeElement;encoding/xml.(*Decoder).unmarshal 0
runtime.main;runtime.doInit;runtime.doInit1;golang.org/x/crypto/x509roots/fallback.init;golang.org/x/crypto/x509roots/fallback.mustParse;crypto/x509.ParseCertificate;crypto/x509.parseCertificate 4681
runtime.mcall;runtime.park_m;runtime.schedule;runtime.resetspinning;runtime.wakep;runtime.startm;runtime.newm;runtime.allocm 769
runtime.main;runtime.doInit;runtime.doInit1;golang.org/x/sys/cpu.init.0;golang.org/x/sys/cpu.initOptions 585
runtime.mstart;runtime.mstart0;runtime.mstart1;runtime.schedule;runtime.resetspinning;runtime.wakep;runtime.startm;runtime.newm;runtime.allocm 513
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/lexers.init;github.com/alecthomas/chroma/v2.TypeRemappingLexer 0
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/styles.init;github.com/alecthomas/chroma/v2/styles.init.func1;github.com/alecthomas/chroma/v2.NewXMLStyle;encoding/xml.(*Decoder).Decode;encoding/xml.(*Decoder).DecodeElement;encoding/xml.(*Decoder).unmarshal;encoding/xml.(*Decoder).unmarshalInterface;github.com/alecthomas/chroma/v2.(*Style).UnmarshalXML 293
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/lexers.init;github.com/alecthomas/chroma/v2/lexers.init.func1;github.com/alecthomas/chroma/v2.MustNewXMLLexer;github.com/alecthomas/chroma/v2.NewXMLLexer;github.com/alecthomas/chroma/v2.fastUnmarshalConfig;encoding/xml.NewDecoder;encoding/xml.(*Decoder).switchToReader;bufio.NewReader;bufio.NewReaderSize 0
runtime.morestack;runtime.newstack;runtime.gopreempt_m;runtime.goschedImpl;runtime.schedule;runtime.stoplockedm;runtime.handoffp;runtime.startm;runtime.newm;runtime.allocm 256
runtime.main;runtime.doInit;runtime.doInit1;github.com/slackhq/nebula/cert.init 256
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/styles.init;github.com/alecthomas/chroma/v2/styles.init.func1;github.com/alecthomas/chroma/v2.NewXMLStyle;encoding/xml.NewDecoder;encoding/xml.(*Decoder).switchToReader;bufio.NewReader;bufio.NewReaderSize 0
runtime.main;runtime.doInit;runtime.doInit1;google.golang.org/protobuf/types/descriptorpb.init 43
runtime.main;runtime.doInit;runtime.doInit1;encoding/xml.init;encoding/xml.map.init.0 28
runtime.main;runtime.doInit;runtime.doInit1;github.com/alecthomas/chroma/v2/lexers.init;github.com/alecthomas/chroma/v2/lexers.init.func1;github.com/alecthomas/chroma/v2.(*LexerRegistry).Register 13
`) + "\n"
		is.Equal(out.String(), wantObjects)
	})
}
