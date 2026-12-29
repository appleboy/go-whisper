package whisper

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/appleboy/go-whisper/config"
	"github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper"
)

func TestEngine_getOutputPath(t *testing.T) {
	type fields struct {
		cfg      *config.Whisper
		ctx      whisper.Context
		model    whisper.Model
		segments []whisper.Segment
	}
	type args struct {
		format string
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   string
	}{
		{
			name: "change wav to txt",
			fields: fields{
				cfg: &config.Whisper{
					AudioPath: "/test/1234/foo.wav",
				},
			},
			args: args{
				format: "txt",
			},
			want: "/test/1234/foo.txt",
		},
		{
			name: "change output folder",
			fields: fields{
				cfg: &config.Whisper{
					AudioPath:    "/test/1234/foo.wav",
					OutputFolder: "/foo/bar",
				},
			},
			args: args{
				format: "txt",
			},
			want: "/foo/bar/foo.txt",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &Engine{
				cfg:      tt.fields.cfg,
				ctx:      tt.fields.ctx,
				model:    tt.fields.model,
				segments: tt.fields.segments,
			}
			if got := e.getOutputPath(tt.args.format); got != tt.want {
				t.Errorf("Engine.getOutputPath() = %v, want %v", got, tt.want)
			}
		})
	}
}

type textContext struct{ whisper.Context }

func (textContext) IsText(token whisper.Token) bool { return token.Id != 99 }

func TestSaveTextPreservesTokenSpacing(t *testing.T) {
	e := &Engine{
		cfg: &config.Whisper{AudioPath: filepath.Join(t.TempDir(), "sample.wav")},
		ctx: textContext{},
	}
	add := e.cbSegment()
	add(whisper.Segment{Text: "merci beaucoup", Tokens: []whisper.Token{
		{Id: 99, Text: "[_BEG_]"}, {Text: " merci"}, {Text: " beaucoup"},
	}})
	add(whisper.Segment{Text: "et à la prochaine", Tokens: []whisper.Token{
		{Text: " et"}, {Text: " à la prochaine"},
	}})
	add(whisper.Segment{Text: ".", Tokens: []whisper.Token{{Text: "."}}})
	add(whisper.Segment{Text: "你好", Tokens: []whisper.Token{{Text: " 你好"}}})
	add(whisper.Segment{Text: "世界", Tokens: []whisper.Token{{Text: "世界"}}})
	add(whisper.Segment{Text: "!"})

	if err := e.Save("txt"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(e.getOutputPath("txt"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "merci beaucoup et à la prochaine. 你好世界!"; string(got) != want {
		t.Errorf("saved text = %q, want %q", got, want)
	}
}
